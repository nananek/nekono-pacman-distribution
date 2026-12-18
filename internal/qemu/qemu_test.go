package qemu

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureImageDownloadsAndVerifies(t *testing.T) {
	image := []byte("fake-arch-cloud-image")
	sum := sha256.Sum256(image)
	hexSum := hex.EncodeToString(sum[:])

	mux := http.NewServeMux()
	mux.HandleFunc("/image.qcow2", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(image) })
	mux.HandleFunc("/image.qcow2.SHA256", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(hexSum + "  Arch-Linux-x86_64-cloudimg.qcow2\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dir := t.TempDir()
	dst := filepath.Join(dir, "image.qcow2")
	if err := EnsureImage(context.Background(), ImageSpec{
		Path: dst, URL: srv.URL + "/image.qcow2", ChecksumURL: srv.URL + "/image.qcow2.SHA256",
	}); err != nil {
		t.Fatalf("EnsureImage: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != string(image) {
		t.Fatalf("image content mismatch: %v %q", err, got)
	}
	// Second call is a stat and must not download again (server can be closed).
	srv.Close()
	if err := EnsureImage(context.Background(), ImageSpec{
		Path: dst, URL: srv.URL + "/image.qcow2", ChecksumURL: srv.URL + "/image.qcow2.SHA256",
	}); err != nil {
		t.Fatalf("EnsureImage cached: %v", err)
	}
}

func TestEnsureImageChecksumMismatch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/image.qcow2", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("tampered")) })
	mux.HandleFunc("/image.qcow2.SHA256", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("0", 64) + "  image.qcow2\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dst := filepath.Join(t.TempDir(), "image.qcow2")
	err := EnsureImage(context.Background(), ImageSpec{
		Path: dst, URL: srv.URL + "/image.qcow2", ChecksumURL: srv.URL + "/image.qcow2.SHA256",
	})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	if _, statErr := os.Stat(dst); !os.IsNotExist(statErr) {
		t.Fatalf("image must not be left behind after mismatch: %v", statErr)
	}
}

func TestBuildArgvIncludesVsockAndShares(t *testing.T) {
	cfg := Config{
		QemuBin: "qemu-system-x86_64", CPUs: 2, MemMiB: 1024,
		RepoDir: "/data/repo", SecretsDir: "/data/sec", QemuSandbox: true,
	}
	argv := BuildArgv(cfg, 42, "/run/overlay.qcow2", "/run/seed.iso", "/run/console.log")
	joined := strings.Join(argv, " ")
	for _, want := range []string{
		"qemu-system-x86_64", "vhost-vsock-pci,guest-cid=42",
		"mount_tag=repo", "path=/data/repo", "mount_tag=secrets", "readonly=on",
		"-sandbox", "on,obsolete=deny", "file=/run/seed.iso", "serial file:/run/console.log",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("argv missing %q: %s", want, joined)
		}
	}
}

func TestCloudConfigMountsAndStartsAgent(t *testing.T) {
	ud := cloudConfig(Config{
		RepoDir: "/data/repo", SecretsDir: "/data/sec", Allowlist: "/data/egress.txt",
	})
	for _, want := range []string{
		"#cloud-config", "name: agent", "uid: 1000", "userdel -r arch", "mount -t 9p",
		"repo /work", "secrets /home/agent/.config",
		"nekono-pacman-builder", "\"-repo\", \"/work\"", "egress-allowlist.txt",
		"http://10.0.2.2:18080", "egress.nft", "nft -f", "\"0755\"", "\"0644\"",
		"nekono-pacman-sync", "pacman -Syu --noconfirm --disable-sandbox",
		"\"/usr/local/bin/nekono-pacman-sync\"",
		"ELECTRON_GET_USE_PROXY=1", "NODE_USE_ENV_PROXY=1", "GLOBAL_AGENT_HTTPS_PROXY=http://10.0.2.2:18080",
		"YARN_HTTPS_PROXY=http://10.0.2.2:18080", "npm_config_https_proxy=http://10.0.2.2:18080",
		"\"--unit=nekono-pacman-builder\"", "\"--uid=agent\"", "no_proxy=localhost,127.0.0.1,10.0.2.2",
	} {
		if !strings.Contains(ud, want) {
			t.Errorf("user-data missing %q:\n%s", want, ud)
		}
	}
}

func TestConfigFromEnvDefaults(t *testing.T) {
	cfg := ConfigFromEnv(func(string) string { return "" })
	if cfg.BaseImage == "" || cfg.RepoDir == "" || cfg.BuilderBin == "" || cfg.VsockPort != 7000 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if !strings.Contains(cfg.ImageURL, "geo.mirror.pkgbuild.com") {
		t.Fatalf("unexpected image URL: %s", cfg.ImageURL)
	}
}
