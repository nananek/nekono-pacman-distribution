// Command nekono-pacman-broker is the distroless control-plane container.
//
// It exposes the only network entrypoint for Muse: an SSH endpoint on
// 127.0.0.1:2222 inside the Tailscale sidecar network namespace. There is no
// shell. Each SSH session lazily spawns one ephemeral QEMU builder VM and
// forwards JSON-lines typed tool requests to it over AF_VSOCK. Secrets and
// repo files stay in the broker's mounted volumes / shared 9p mounts; the
// broker binary itself only needs the static Go runtime and qemu helpers baked
// into the image.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/nananek/nekono-pacman-distribution/internal/broker"
	"github.com/nananek/nekono-pacman-distribution/internal/egress"
	"github.com/nananek/nekono-pacman-distribution/internal/qemu"
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	stateDefault := envOr("NEKONO_BROKER_STATE_DIR", "/var/lib/nekono-pacman-broker")
	listen := flag.String("listen", envOr("NEKONO_BROKER_SSH_ADDR", "127.0.0.1:2222"), "SSH listen address (loopback inside the tailscale sidecar netns)")
	user := flag.String("user", envOr("NEKONO_BROKER_SSH_USER", "agent"), "allowed SSH user")
	authKeys := flag.String("authorized-keys", envOr("NEKONO_BROKER_AUTHORIZED_KEYS", filepath.Join(stateDefault, "authorized_keys")), "authorized public keys file")
	hostKey := flag.String("host-key", envOr("NEKONO_BROKER_HOST_KEY", filepath.Join(stateDefault, "ssh_host_ed25519_key")), "SSH host key path (generated if missing)")
	callTimeoutSec := flag.Int("call-timeout-sec", envInt("NEKONO_BROKER_CALL_TIMEOUT_SEC", 0), "per-tool timeout in seconds (0 = no timeout)")
	flag.Parse()

	qcfg := qemu.ConfigFromEnv(os.Getenv)
	qcfg.WorkDir = envOr("NEKONO_BUILDER_WORK_DIR", qcfg.WorkDir)
	qcfg.BuilderBin = envOr("NEKONO_BUILDER_BIN", qcfg.BuilderBin)
	qcfg.BaseImage = envOr("NEKONO_BUILDER_IMAGE", qcfg.BaseImage)
	qcfg.RepoDir = envOr("NEKONO_BROKER_REPO_DIR", qcfg.RepoDir)
	if qcfg.SecretsDir == "" {
		qcfg.SecretsDir = os.Getenv("NEKONO_BROKER_SECRETS_DIR")
	}
	if qcfg.Allowlist != "" {
		if _, err := os.Stat(qcfg.Allowlist); err != nil {
			log.Printf("egress allowlist %s is not accessible: %v (continuing without it)", qcfg.Allowlist, err)
			qcfg.Allowlist = ""
		}
	}
	qcfg.Logf = log.Printf

	if err := os.MkdirAll(qcfg.WorkDir, 0o700); err != nil {
		log.Fatalf("work dir: %v", err)
	}
	if err := os.MkdirAll(qcfg.RepoDir, 0o755); err != nil {
		log.Fatalf("repo dir: %v", err)
	}

	mgr, err := qemu.NewManager(qcfg)
	if err != nil {
		log.Fatalf("qemu manager: %v", err)
	}
	proxy, err := egress.New(egress.Config{
		Addr:          envOr("NEKONO_EGRESS_PROXY_ADDR", "127.0.0.1:18080"),
		AllowlistPath: qcfg.Allowlist,
		RepoDir:       qcfg.RepoDir,
		Logf:          log.Printf,
	})
	if err != nil {
		log.Fatalf("egress proxy: %v", err)
	}
	srv, err := broker.NewServer(broker.Config{
		Addr:               *listen,
		User:               *user,
		AuthorizedKeysPath: *authKeys,
		HostKeyPath:        *hostKey,
		CallTimeout:        time.Duration(*callTimeoutSec) * time.Second,
		Logf:               log.Printf,
	}, func(ctx context.Context) (broker.Backend, error) {
		return mgr.NewSession(ctx)
	})
	if err != nil {
		log.Fatalf("broker: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := proxy.Serve(ctx); err != nil {
			log.Printf("egress proxy stopped: %v", err)
		}
	}()
	defer proxy.Close()
	log.Printf("nekono-pacman-broker listening on %s (user=%s, builder-image=%s, egress-proxy=%s)",
		*listen, *user, qcfg.BaseImage, proxy.Addr())
	if err := srv.Serve(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
