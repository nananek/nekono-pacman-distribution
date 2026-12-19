// Package qemu spawns the ephemeral Arch builder VM for the broker.
//
// The broker itself is a distroless/static Go binary, so this package is the
// only process-management path it needs: create a qcow2 overlay from the Arch
// cloud image, generate a NoCloud seed ISO with cloud-init, start
// qemu-system-x86_64 with a vhost-vsock device, and talk to the guest agent
// over AF_VSOCK. The VM is destroyed when the broker session ends.
package qemu

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mdlayher/vsock"
	"github.com/nananek/nekono-pacman-distribution/internal/builder"
)

// Config is the runtime configuration of the builder VM manager.
type Config struct {
	BaseImage       string
	ImageURL        string
	ChecksumURL     string
	WorkDir         string
	BuilderBin      string
	Allowlist       string // optional egress allowlist copied into the guest
	RepoDir         string // host directory shared as 9p tag "repo" (mounted /work)
	SecretsDir      string // optional host directory shared read-only as "secrets" (/home/agent/.config)
	CPUs            int
	MemMiB          int
	DiskSize        string // optional qcow2 virtual size (e.g. "80G")
	VsockPort       uint32
	EgressProxyPort int
	QemuBin         string
	QemuImgBin      string
	XorrisoBin      string
	QemuSandbox     bool
	KeepWork        bool
	ReadyTimeout    time.Duration
	Logf            func(string, ...any)
}

// Manager creates one ephemeral builder VM per broker SSH session.
type Manager struct {
	cfg Config
}

// NewManager validates cfg and returns a Manager.
func NewManager(cfg Config) (*Manager, error) {
	if cfg.BaseImage == "" {
		return nil, fmt.Errorf("qemu: BaseImage is required")
	}
	if cfg.WorkDir == "" {
		return nil, fmt.Errorf("qemu: WorkDir is required")
	}
	if cfg.BuilderBin == "" {
		return nil, fmt.Errorf("qemu: BuilderBin is required")
	}
	if cfg.RepoDir == "" {
		return nil, fmt.Errorf("qemu: RepoDir is required")
	}
	if cfg.CPUs <= 0 {
		cfg.CPUs = 4
	}
	if cfg.MemMiB <= 0 {
		cfg.MemMiB = 8192
	}
	if cfg.VsockPort == 0 {
		cfg.VsockPort = 7000
	}
	if cfg.EgressProxyPort == 0 {
		cfg.EgressProxyPort = 18080
	}
	if cfg.QemuBin == "" {
		cfg.QemuBin = "qemu-system-x86_64"
	}
	if cfg.QemuImgBin == "" {
		cfg.QemuImgBin = "qemu-img"
	}
	if cfg.XorrisoBin == "" {
		cfg.XorrisoBin = "xorriso"
	}
	if cfg.ReadyTimeout <= 0 {
		cfg.ReadyTimeout = 5 * time.Minute
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	return &Manager{cfg: cfg}, nil
}

// Session is one running builder VM. It implements the broker's backend
// interface: Call forwards a typed tool request over vsock; Close destroys
// the VM and removes its ephemeral files.
type Session struct {
	cfg      Config
	dir      string
	cid      uint32
	cmd      *exec.Cmd
	exited   chan error
	close    sync.Once
	closeErr error
}

// NewSession creates an overlay, seed ISO and starts the builder VM, waiting
// until the guest agent answers ping over vsock.
func (m *Manager) NewSession(ctx context.Context) (*Session, error) {
	if err := EnsureImage(ctx, ImageSpec{Path: m.cfg.BaseImage, URL: m.cfg.ImageURL, ChecksumURL: m.cfg.ChecksumURL}); err != nil {
		return nil, err
	}
	if st, err := os.Stat(m.cfg.RepoDir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("qemu: repo dir %s is not a directory", m.cfg.RepoDir)
	}
	id, err := randomHex(8)
	if err != nil {
		return nil, err
	}
	cid, err := randomCID()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(m.cfg.WorkDir, "session-"+id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Session{cfg: m.cfg, dir: dir, cid: cid, exited: make(chan error, 1)}
	started := false
	defer func() {
		if !started {
			_ = s.Close()
		}
	}()

	overlay := filepath.Join(dir, "overlay.qcow2")
	if err := m.makeOverlay(overlay); err != nil {
		return nil, err
	}
	seed, err := m.makeSeed(dir, id)
	if err != nil {
		return nil, err
	}
	argv := BuildArgv(m.cfg, cid, overlay, seed, filepath.Join(dir, "console.log"))
	m.cfg.Logf("starting builder VM cid=%d dir=%s", cid, dir)
	logFile, err := os.OpenFile(filepath.Join(dir, "qemu.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	// QEMU (and thus the 9p server serving /work and /secrets) runs with the
	// uid/gid that owns RepoDir (normally kts_sz = 1000), not the broker's
	// container root. security_model=none creates new host files with the
	// QEMU process's uid/gid; running as root would leave root-owned files in
	// the kts_sz-owned repo and break subsequent guest writes (e.g. FETCH_HEAD).
	cred, err := qemuCredential(m.cfg.RepoDir)
	if err != nil {
		logFile.Close()
		return nil, fmt.Errorf("qemu credential: %w", err)
	}
	if cred != nil {
		// The per-session dir is dropped to the repo owner uid/gid, but the
		// parent WorkDir (state/run, created 0700 root) must be traversable
		// (execute-only) so QEMU can open overlay.qcow2 / seed.iso / console.log.
		if err := os.Chmod(m.cfg.WorkDir, 0o711); err != nil {
			logFile.Close()
			return nil, fmt.Errorf("chmod work dir for qemu: %w", err)
		}
		if err := chownTree(dir, int(cred.Uid), int(cred.Gid)); err != nil {
			logFile.Close()
			return nil, fmt.Errorf("chown work dir for qemu: %w", err)
		}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	// Own process group so Close can stop qemu (and any helper it spawned)
	// without touching the broker process itself.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Credential: cred}
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, fmt.Errorf("start qemu: %w", err)
	}
	s.cmd = cmd
	go func() {
		err := cmd.Wait()
		logFile.Close()
		s.exited <- err
	}()
	started = true

	if err := s.waitReady(ctx); err != nil {
		_ = s.Close()
		return nil, err
	}
	m.cfg.Logf("builder VM ready cid=%d", cid)
	return s, nil
}

// qemuCredential returns the uid/gid/groups QEMU should run as when the
// broker container runs as root. The repo directory's owner is the target
// (host kts_sz user); the kvm group is added so /dev/kvm and /dev/vhost-vsock
// (usually root:kvm 0660) remain openable after dropping root.
func qemuCredential(repoDir string) (*syscall.Credential, error) {
	if os.Geteuid() != 0 {
		return nil, nil
	}
	st, err := os.Stat(repoDir)
	if err != nil {
		return nil, err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, nil
	}
	uid, gid := sys.Uid, sys.Gid
	groups := []uint32{}
	seen := map[uint32]bool{gid: true}
	for _, dev := range []string{"/dev/kvm", "/dev/vhost-vsock"} {
		dst, err := os.Stat(dev)
		if err != nil {
			continue
		}
		if ds, ok := dst.Sys().(*syscall.Stat_t); ok && !seen[ds.Gid] {
			groups = append(groups, ds.Gid)
			seen[ds.Gid] = true
		}
	}
	return &syscall.Credential{Uid: uid, Gid: gid, Groups: groups}, nil
}

func chownTree(root string, uid, gid int) error {
	return filepath.Walk(root, func(path string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(path, uid, gid)
	})
}

func (m *Manager) makeOverlay(overlay string) error {
	args := []string{"create", "-q", "-f", "qcow2", "-b", m.cfg.BaseImage, "-F", "qcow2", overlay}
	if m.cfg.DiskSize != "" {
		args = append(args, m.cfg.DiskSize)
	}
	out, err := exec.Command(m.cfg.QemuImgBin, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("qemu-img create: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (m *Manager) makeSeed(dir, id string) (string, error) {
	seedDir := filepath.Join(dir, "seed")
	if err := os.MkdirAll(seedDir, 0o755); err != nil {
		return "", err
	}
	meta := fmt.Sprintf("instance-id: nekono-pacman-builder-%s\nlocal-hostname: nekono-pacman-builder\n", id)
	if err := os.WriteFile(filepath.Join(seedDir, "meta-data"), []byte(meta), 0o600); err != nil {
		return "", err
	}
	userData := cloudConfig(m.cfg)
	if err := os.WriteFile(filepath.Join(seedDir, "user-data"), []byte(userData), 0o600); err != nil {
		return "", err
	}
	iso := filepath.Join(dir, "seed.iso")
	args := []string{
		"-as", "mkisofs", "-quiet", "-output", iso,
		"-volid", "cidata", "-joliet", "-rock", "-graft-points",
		"user-data=" + filepath.Join(seedDir, "user-data"),
		"meta-data=" + filepath.Join(seedDir, "meta-data"),
		"nekono-pacman-builder=" + m.cfg.BuilderBin,
	}
	if m.cfg.Allowlist != "" {
		args = append(args, "egress-allowlist.txt="+m.cfg.Allowlist)
	}
	out, err := exec.Command(m.cfg.XorrisoBin, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("make seed ISO: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return iso, nil
}

// cloudConfig builds the NoCloud user-data for an ephemeral builder VM.
// It creates the unprivileged agent user, installs the agent binary from the
// seed ISO, mounts the repo and optional secrets shares via virtio-9p, and
// starts the agent as its own transient systemd unit.
func cloudConfig(cfg Config) string {
	if cfg.EgressProxyPort == 0 {
		cfg.EgressProxyPort = 18080
	}
	proxy := fmt.Sprintf("http://10.0.2.2:%d", cfg.EgressProxyPort)
	var b strings.Builder
	b.WriteString("#cloud-config\n")
	// The official Arch cloud image has arch (uid 1000); replace it with agent
	// at the same uid so the host secrets/ and repo files (owned by uid 1000)
	// stay readable through the 9p shares.
	b.WriteString("bootcmd:\n")
	b.WriteString("  - [ sh, -c, \"userdel -r arch 2>/dev/null || true; groupdel arch 2>/dev/null || true\" ]\n")
	b.WriteString("users:\n")
	b.WriteString("  - name: agent\n")
	b.WriteString("    uid: 1000\n")
	b.WriteString("    shell: /bin/bash\n")
	b.WriteString("    lock_passwd: true\n")
	b.WriteString("    groups: [wheel]\n")
	b.WriteString("    sudo: \"ALL=(ALL) NOPASSWD:ALL\"\n")
	b.WriteString("write_files:\n")
	b.WriteString("  - path: /etc/nekono-pacman/egress.nft\n")
	b.WriteString("    permissions: '0644'\n")
	b.WriteString("    content: |\n")
	for _, line := range []string{
		"table inet nekono_egress {",
		"  chain output {",
		"    type filter hook output priority 0; policy drop;",
		"    oifname \"lo\" accept",
		"    ct state established,related accept",
		fmt.Sprintf("    ip daddr 10.0.2.2 tcp dport %d accept", cfg.EgressProxyPort),
		"    ip daddr 10.0.2.3 tcp dport 53 accept",
		"    ip daddr 10.0.2.3 udp dport 53 accept",
		"  }",
		"}",
	} {
		b.WriteString("      " + line + "\n")
	}
	b.WriteString("  - path: /etc/sudoers.d/nekono-proxy\n")
	b.WriteString("    permissions: '0440'\n")
	b.WriteString("    content: |\n")
	b.WriteString("      Defaults env_keep += \"http_proxy https_proxy HTTP_PROXY HTTPS_PROXY no_proxy NO_PROXY\"\n")
	b.WriteString("  - path: /etc/profile.d/nekono-proxy.sh\n")
	b.WriteString("    permissions: '0644'\n")
	b.WriteString("    content: |\n")
	b.WriteString("      export http_proxy=" + proxy + "\n")
	b.WriteString("      export https_proxy=" + proxy + "\n")
	b.WriteString("      export HTTP_PROXY=" + proxy + "\n")
	b.WriteString("      export HTTPS_PROXY=" + proxy + "\n")
	b.WriteString("      export no_proxy=localhost,127.0.0.1,10.0.2.2\n")
	b.WriteString("      export NO_PROXY=localhost,127.0.0.1,10.0.2.2\n")
	b.WriteString("      export ELECTRON_GET_USE_PROXY=1\n")
	b.WriteString("      export NODE_USE_ENV_PROXY=1\n")
	b.WriteString("      export GLOBAL_AGENT_HTTP_PROXY=" + proxy + "\n")
	b.WriteString("      export GLOBAL_AGENT_HTTPS_PROXY=" + proxy + "\n")
	b.WriteString("      export GLOBAL_AGENT_NO_PROXY=localhost,127.0.0.1,10.0.2.2\n")
	b.WriteString("      export YARN_HTTP_PROXY=" + proxy + "\n")
	b.WriteString("      export YARN_HTTPS_PROXY=" + proxy + "\n")
	b.WriteString("      export npm_config_proxy=" + proxy + "\n")
	b.WriteString("      export npm_config_https_proxy=" + proxy + "\n")
	// The Arch cloud image starts with no pacman sync databases, and its
	// /etc/pacman.conf includes the local [nekono] repo. Without a sync,
	// `makepkg -s` fails with "database file for '...' does not exist".
	// The VM is ephemeral, so sync + upgrade at boot is safe.
	b.WriteString("  - path: /usr/local/bin/nekono-pacman-sync\n")
	b.WriteString("    permissions: '0755'\n")
	b.WriteString("    content: |\n")
	for _, line := range []string{
		"#!/bin/sh",
		"set -u",
		"export http_proxy=" + proxy,
		"export https_proxy=" + proxy,
		"export HTTP_PROXY=\"$http_proxy\"",
		"export HTTPS_PROXY=\"$https_proxy\"",
		"export no_proxy=localhost,127.0.0.1,10.0.2.2",
		"export NO_PROXY=\"$no_proxy\"",
		"for i in 1 2 3; do",
		"  if pacman -Syu --noconfirm --disable-sandbox; then",
		"    echo \"nekono: pacman -Syu ok\" >&2",
		"    exit 0",
		"  fi",
		"  echo \"nekono: pacman -Syu failed (attempt $i); retrying\" >&2",
		"  sleep 3",
		"done",
		"echo \"nekono: WARN pacman -Syu failed; continuing with missing/stale db\" >&2",
		"exit 0",
	} {
		b.WriteString("      " + line + "\n")
	}
	b.WriteString("runcmd:\n")
	b.WriteString("  - [mkdir, -p, /run/nekono-seed]\n")
	b.WriteString("  - [mount, -o, ro, /dev/disk/by-label/cidata, /run/nekono-seed]\n")
	b.WriteString("  - [install, -m, \"0755\", /run/nekono-seed/nekono-pacman-builder, /usr/local/bin/nekono-pacman-builder]\n")
	if cfg.Allowlist != "" {
		b.WriteString("  - [install, -D, -m, \"0644\", /run/nekono-seed/egress-allowlist.txt, /etc/nekono-pacman/egress-allowlist.txt]\n")
	}
	b.WriteString("  - [umount, /run/nekono-seed]\n")
	b.WriteString("  - [mkdir, -p, /work]\n")
	b.WriteString("  - [sh, -c, \"modprobe 9pnet_virtio 9p 2>/dev/null || true; mount -t 9p -o trans=virtio,version=9p2000.L,access=any,msize=262144 repo /work\"]\n")
	if cfg.SecretsDir != "" {
		b.WriteString("  - [mkdir, -p, /home/agent/.config]\n")
		b.WriteString("  - [sh, -c, \"mount -t 9p -o trans=virtio,version=9p2000.L,access=any,msize=262144 secrets /home/agent/.config\"]\n")
	}
	b.WriteString("  - [sh, -c, \"runuser -u agent -- git config --global --add safe.directory /work || true\"]\n")
	b.WriteString("  - [sh, -c, \"modprobe vmw_vsock_virtio_transport vsock 2>/dev/null || true\"]\n")
	b.WriteString("  - [sh, -c, \"if command -v nft >/dev/null 2>&1; then nft -f /etc/nekono-pacman/egress.nft; else echo 'nekono: nftables is missing; egress allowlist not enforced' >&2; fi\"]\n")
	b.WriteString("  - [sh, -c, \"/usr/local/bin/nekono-pacman-sync\"]\n")
	b.WriteString("  - [" + quotedList("systemd-run",
		"--unit=nekono-pacman-builder",
		"--uid=agent",
		"--collect",
		"--setenv=HOME=/home/agent",
		"--setenv=NEKONO_REPO_ROOT=/work",
		"--setenv=http_proxy="+proxy,
		"--setenv=https_proxy="+proxy,
		"--setenv=HTTP_PROXY="+proxy,
		"--setenv=HTTPS_PROXY="+proxy,
		"--setenv=no_proxy=localhost,127.0.0.1,10.0.2.2",
		"--setenv=NO_PROXY=localhost,127.0.0.1,10.0.2.2",
		// Node clients used by package builds (electron postinstall via
		// @electron/get/got, yarn, npm/npx) need explicit proxy awareness;
		// nftables drops direct connections, so without these they time out.
		"--setenv=ELECTRON_GET_USE_PROXY=1",
		// Node 24+ built-in fetch/http honors HTTPS_PROXY with this flag;
		// corepack (npx yarn/corepack install) otherwise connects directly.
		"--setenv=NODE_USE_ENV_PROXY=1",
		"--setenv=GLOBAL_AGENT_HTTP_PROXY="+proxy,
		"--setenv=GLOBAL_AGENT_HTTPS_PROXY="+proxy,
		"--setenv=GLOBAL_AGENT_NO_PROXY=localhost,127.0.0.1,10.0.2.2",
		"--setenv=YARN_HTTP_PROXY="+proxy,
		"--setenv=YARN_HTTPS_PROXY="+proxy,
		"--setenv=npm_config_proxy="+proxy,
		"--setenv=npm_config_https_proxy="+proxy,
		"/usr/local/bin/nekono-pacman-builder",
		"-repo", "/work",
		"-config", "/work/.agent/builder.json") + "]\n")
	return b.String()
}

func quotedList(args ...string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = fmt.Sprintf("%q", a)
	}
	return strings.Join(q, ", ")
}

// BuildArgv returns the qemu-system-x86_64 command line for one builder VM.
func BuildArgv(cfg Config, cid uint32, overlay, seed, consoleLog string) []string {
	argv := []string{
		cfg.QemuBin,
		"-machine", "q35,accel=kvm",
		"-cpu", "host,-svm,-vmx",
		"-smp", strconv.Itoa(cfg.CPUs),
		"-m", strconv.Itoa(cfg.MemMiB),
		"-nographic",
		"-serial", "file:" + consoleLog,
		"-monitor", "none",
		"-drive", "file=" + overlay + ",if=none,id=root,format=qcow2,discard=unmap",
		"-device", "virtio-blk-pci,drive=root,bootindex=0",
		"-drive", "file=" + seed + ",if=virtio,format=raw,readonly=on",
		"-netdev", "user,id=n0,ipv6=off",
		"-device", "virtio-net-pci,netdev=n0",
		"-device", "virtio-rng-pci",
		"-device", fmt.Sprintf("vhost-vsock-pci,guest-cid=%d", cid),
	}
	if cfg.QemuSandbox {
		argv = append(argv, "-sandbox", "on,obsolete=deny,elevateprivileges=deny,spawn=deny,resourcecontrol=deny")
	}
	if cfg.RepoDir != "" {
		argv = append(argv,
			"-fsdev", "local,id=repo,path="+qemuPath(cfg.RepoDir)+",security_model=none",
			"-device", "virtio-9p-pci,fsdev=repo,mount_tag=repo",
		)
	}
	if cfg.SecretsDir != "" {
		argv = append(argv,
			"-fsdev", "local,id=secrets,path="+qemuPath(cfg.SecretsDir)+",security_model=none,readonly=on",
			"-device", "virtio-9p-pci,fsdev=secrets,mount_tag=secrets",
		)
	}
	return argv
}

func qemuPath(p string) string {
	// QEMU option values use ',' as a separator; double it for a literal comma.
	return strings.ReplaceAll(p, ",", ",,")
}

func (s *Session) waitReady(ctx context.Context) error {
	deadline := time.Now().Add(s.cfg.ReadyTimeout)
	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("builder VM did not become ready within %s", s.cfg.ReadyTimeout)
		}
		select {
		case err := <-s.exited:
			return fmt.Errorf("qemu exited before ready: %v (see %s)", err, filepath.Join(s.dir, "qemu.log"))
		default:
		}
		tctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		resp, err := s.callGuest(tctx, builder.Request{Tool: "ping"})
		cancel()
		if err == nil && resp.OK {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (s *Session) dial(ctx context.Context) (net.Conn, error) {
	type result struct {
		c   net.Conn
		err error
	}
	ch := make(chan result, 1)
	go func() {
		c, err := vsock.Dial(s.cid, s.cfg.VsockPort, nil)
		if err != nil {
			ch <- result{err: err}
			return
		}
		ch <- result{c: c}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		return r.c, nil
	}
}

func (s *Session) callGuest(ctx context.Context, req builder.Request) (builder.Response, error) {
	return builder.Call(ctx, s.dial, req)
}

// Call implements the broker backend interface: one typed tool request is
// forwarded to the guest agent over vsock.
func (s *Session) Call(ctx context.Context, req builder.Request) (builder.Response, error) {
	return s.callGuest(ctx, req)
}

// Close stops the builder VM and removes its ephemeral files. It is safe to
// call more than once.
func (s *Session) Close() error {
	s.close.Do(func() {
		if s.cmd != nil && s.cmd.Process != nil {
			_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGTERM)
			select {
			case <-s.exited:
			case <-time.After(5 * time.Second):
				_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
				select {
				case <-s.exited:
				case <-time.After(2 * time.Second):
				}
			}
		}
		if !s.cfg.KeepWork && s.dir != "" {
			if err := os.RemoveAll(s.dir); err != nil {
				s.closeErr = err
			}
		}
	})
	return s.closeErr
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func randomCID() (uint32, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return 0, err
	}
	v := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	// Guest CID 0-2 are reserved (hypervisor/host/local); keep within a safe range.
	return 3 + (v % (1 << 30)), nil
}

// ConfigFromEnv is a small helper for main; explicit flags can override.
func ConfigFromEnv(getenv func(string) string) Config {
	atoi := func(s string, def int) int {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			return n
		}
		return def
	}
	state := getenv("NEKONO_BROKER_STATE_DIR")
	if state == "" {
		state = "/var/lib/nekono-pacman-broker"
	}
	return Config{
		BaseImage:       firstNonEmpty(getenv("NEKONO_BUILDER_IMAGE"), filepath.Join(state, "Arch-Linux-x86_64-cloudimg.qcow2")),
		ImageURL:        firstNonEmpty(getenv("NEKONO_BUILDER_IMAGE_URL"), "https://geo.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2"),
		ChecksumURL:     firstNonEmpty(getenv("NEKONO_BUILDER_IMAGE_SHA256_URL"), "https://geo.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2.SHA256"),
		WorkDir:         firstNonEmpty(getenv("NEKONO_BUILDER_WORK_DIR"), filepath.Join(state, "run")),
		BuilderBin:      firstNonEmpty(getenv("NEKONO_BUILDER_BIN"), "/usr/local/bin/nekono-pacman-builder"),
		Allowlist:       firstNonEmpty(getenv("NEKONO_EGRESS_ALLOWLIST"), "/etc/nekono-pacman-broker/egress-allowlist.txt"),
		RepoDir:         firstNonEmpty(getenv("NEKONO_BROKER_REPO_DIR"), filepath.Join(state, "repo")),
		SecretsDir:      getenv("NEKONO_BROKER_SECRETS_DIR"),
		CPUs:            atoi(getenv("NEKONO_BUILDER_CPUS"), 4),
		MemMiB:          atoi(getenv("NEKONO_BUILDER_MEM_MB"), 8192),
		DiskSize:        getenv("NEKONO_BUILDER_DISK_SIZE"),
		VsockPort:       uint32(atoi(getenv("NEKONO_BUILDER_VSOCK_PORT"), 7000)),
		EgressProxyPort: atoi(getenv("NEKONO_EGRESS_PROXY_PORT"), 18080),
		QemuBin:         firstNonEmpty(getenv("NEKONO_QEMU_BIN"), "/usr/bin/qemu-system-x86_64"),
		QemuImgBin:      firstNonEmpty(getenv("NEKONO_QEMU_IMG_BIN"), "/usr/bin/qemu-img"),
		XorrisoBin:      firstNonEmpty(getenv("NEKONO_XORRISO_BIN"), "/usr/bin/xorriso"),
		QemuSandbox:     true,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
