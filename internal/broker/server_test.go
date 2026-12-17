package broker

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/nananek/nekono-pacman-distribution/internal/builder"
)

type fakeBackend struct {
	mu     sync.Mutex
	calls  []builder.Request
	closed bool
}

func (f *fakeBackend) Call(_ context.Context, req builder.Request) (builder.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req)
	if req.Tool == "list_tools" {
		return builder.Response{OK: true, Summary: "1 tool", Data: json.RawMessage(`{"tools":[]}`)}, nil
	}
	return builder.Response{OK: true, Summary: "ran " + req.Tool, Data: req.Args}, nil
}

func (f *fakeBackend) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func writeAuthorizedKey(t *testing.T, dir string) (ssh.Signer, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "authorized_keys")
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub))) + " test@example\n"
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	return signer, path
}

func startTestBroker(t *testing.T, factory BackendFactory) *Server {
	t.Helper()
	dir := t.TempDir()
	_, keysPath := writeAuthorizedKey(t, dir)
	srv, err := NewServer(Config{
		Addr:               "127.0.0.1:0",
		User:               "agent",
		AuthorizedKeysPath: keysPath,
		HostKeyPath:        filepath.Join(dir, "host_ed25519"),
	}, factory)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); _ = srv.Close() })
	go func() { _ = srv.Serve(ctx) }()
	return srv
}

func dialTest(t *testing.T, srv *Server, signer ssh.Signer, user string) *ssh.Client {
	t.Helper()
	cfg := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	c, err := ssh.Dial("tcp", srv.Addr().String(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestBrokerForwardsTypedTools(t *testing.T) {
	// writeAuthorizedKey returns signer+path; startTestBroker generates its
	// own keypair, so create the client signer and server in one place here.
	dir := t.TempDir()
	signer, keysPath := writeAuthorizedKey(t, dir)
	var be *fakeBackend
	srv, err := NewServer(Config{
		Addr:               "127.0.0.1:0",
		User:               "agent",
		AuthorizedKeysPath: keysPath,
		HostKeyPath:        filepath.Join(dir, "host_ed25519"),
	}, func(context.Context) (Backend, error) {
		be = &fakeBackend{}
		return be, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Serve(ctx) }()
	defer srv.Close()

	client := dialTest(t, srv, signer, "agent")
	sess, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatal(err)
	}
	_, _ = stdin.Write([]byte(`{"id":"a","tool":"fs_read","args":{"path":"x"}}` + "\n"))
	buf := make([]byte, 4096)
	n, err := stdout.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	var resp builder.Response
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		t.Fatalf("response: %v (%s)", err, buf[:n])
	}
	if !resp.OK || resp.ID != "a" || resp.Summary != "ran fs_read" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	// ping is handled by the broker and must not spawn a VM.
	_, _ = stdin.Write([]byte(`{"id":"b","tool":"ping"}` + "\n"))
	n, err = stdout.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.OK || !strings.Contains(resp.Summary, "pong") {
		t.Fatalf("ping response: %+v", resp)
	}
	be.mu.Lock()
	calls := len(be.calls)
	be.mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected 1 backend call, got %d", calls)
	}
}

func TestBrokerRejectsUnknownUser(t *testing.T) {
	dir := t.TempDir()
	signer, keysPath := writeAuthorizedKey(t, dir)
	srv, err := NewServer(Config{
		Addr:               "127.0.0.1:0",
		User:               "agent",
		AuthorizedKeysPath: keysPath,
		HostKeyPath:        filepath.Join(dir, "host_ed25519"),
	}, func(context.Context) (Backend, error) { return &fakeBackend{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Serve(ctx) }()
	defer srv.Close()

	_, err = ssh.Dial("tcp", srv.Addr().String(), &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err == nil {
		t.Fatal("expected unknown user to be rejected")
	}
}

func TestValidExecCommand(t *testing.T) {
	for _, ok := range []string{"", "nekono-pacman-broker", "/usr/local/bin/nekono-pacman-broker", "tool"} {
		if !validExecCommand(ok) {
			t.Errorf("expected %q to be accepted", ok)
		}
	}
	for _, bad := range []string{"bash", "sh -c id", "env", "git status"} {
		if validExecCommand(bad) {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

// Keep net imported for the address type check in compile-time assertions.
var _ net.Conn = (net.Conn)(nil)
