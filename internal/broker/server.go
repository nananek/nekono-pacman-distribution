// Package broker is the trusted SSH endpoint exposed through the Tailscale
// sidecar. It has no shell: every SSH session is a JSON-lines typed tool RPC
// forwarded to one ephemeral QEMU builder VM over vsock.
package broker

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/nananek/nekono-pacman-distribution/internal/builder"
)

// Backend is one spawned builder VM.
type Backend interface {
	Call(ctx context.Context, req builder.Request) (builder.Response, error)
	Close() error
}

// BackendFactory spawns a fresh builder VM for one SSH session.
type BackendFactory func(ctx context.Context) (Backend, error)

// Config configures the broker SSH server.
type Config struct {
	Addr               string
	User               string
	AuthorizedKeysPath string
	HostKeyPath        string
	CallTimeout        time.Duration
	Logf               func(string, ...any)
}

// Server is the broker SSH server.
type Server struct {
	cfg      Config
	signer   ssh.Signer
	allowed  map[string]bool
	factory  BackendFactory
	ln       net.Listener
	logf     func(string, ...any)
	mu       sync.Mutex
	closed   bool
	cancel   context.CancelFunc
	conns    map[net.Conn]struct{}
	activeWG sync.WaitGroup
}

// NewServer loads/generates the host key, loads authorized keys and binds the
// SSH listener.
func NewServer(cfg Config, factory BackendFactory) (*Server, error) {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:2222"
	}
	if cfg.User == "" {
		cfg.User = "agent"
	}
	if cfg.AuthorizedKeysPath == "" {
		return nil, fmt.Errorf("broker: authorized keys path is required")
	}
	if cfg.HostKeyPath == "" {
		return nil, fmt.Errorf("broker: host key path is required")
	}
	if factory == nil {
		return nil, fmt.Errorf("broker: backend factory is required")
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	allowed, err := loadAuthorizedKeys(cfg.AuthorizedKeysPath)
	if err != nil {
		return nil, err
	}
	signer, err := loadOrCreateHostKey(cfg.HostKeyPath)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("broker: listen %s: %w", cfg.Addr, err)
	}
	return &Server{cfg: cfg, signer: signer, allowed: allowed, factory: factory, ln: ln, logf: cfg.Logf, conns: map[net.Conn]struct{}{}}, nil
}

// Addr returns the bound listener address (useful with :0 in tests).
func (s *Server) Addr() net.Addr { return s.ln.Addr() }

// Serve accepts SSH connections until ctx is cancelled or the listener fails.
func (s *Server) Serve(ctx context.Context) error {
	srvCtx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	defer cancel()
	for {
		c, err := s.ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			_ = c.Close()
			return nil
		}
		s.conns[c] = struct{}{}
		s.mu.Unlock()
		s.activeWG.Add(1)
		go func() {
			defer s.activeWG.Done()
			defer func() {
				s.mu.Lock()
				delete(s.conns, c)
				s.mu.Unlock()
			}()
			s.handleConn(srvCtx, c)
		}()
	}
}

// Close stops accepting connections, cancels active sessions and waits for
// their handlers (including builder VM teardown).
func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	cancel := s.cancel
	conns := make([]net.Conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	err := s.ln.Close()
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	s.activeWG.Wait()
	return err
}

func (s *Server) handleConn(ctx context.Context, raw net.Conn) {
	defer raw.Close()
	connCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sshCfg := &ssh.ServerConfig{
		ServerVersion: "SSH-2.0-nekono-pacman-broker",
		MaxAuthTries:  3,
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if c.User() != s.cfg.User {
				return nil, fmt.Errorf("user %q is not allowed", c.User())
			}
			if !s.allowed[string(key.Marshal())] {
				return nil, fmt.Errorf("public key is not authorized")
			}
			return &ssh.Permissions{Extensions: map[string]string{"pubkey-fp": ssh.FingerprintSHA256(key)}}, nil
		},
	}
	sshCfg.AddHostKey(s.signer)

	sconn, chans, reqs, err := ssh.NewServerConn(raw, sshCfg)
	if err != nil {
		s.logf("ssh handshake from %s failed: %v", raw.RemoteAddr(), err)
		return
	}
	defer sconn.Close()
	s.logf("ssh connected from %s (%s)", raw.RemoteAddr(), sconn.ClientVersion())
	// Global requests (tcpip-forward, etc.) are refused by DiscardRequests.
	go ssh.DiscardRequests(reqs)

	var sessions sync.WaitGroup
	defer sessions.Wait()
	for newCh := range chans {
		if newCh.ChannelType() != "session" {
			_ = newCh.Reject(ssh.UnknownChannelType, "only session channels are supported")
			continue
		}
		ch, chReqs, err := newCh.Accept()
		if err != nil {
			continue
		}
		sessions.Add(1)
		go func() {
			defer sessions.Done()
			s.handleSession(connCtx, ch, chReqs)
		}()
	}
}

func (s *Server) handleSession(ctx context.Context, ch ssh.Channel, reqs <-chan *ssh.Request) {
	defer ch.Close()
	started := false
	for req := range reqs {
		if started {
			_ = req.Reply(false, nil)
			continue
		}
		switch req.Type {
		case "pty-req", "window-change":
			// A connector may open a PTY for its terminal view. We do not use
			// it (the session is JSON-lines), but accepting the request keeps
			// generic SSH clients happy.
			_ = req.Reply(true, nil)
		case "env":
			_ = req.Reply(false, nil)
		case "shell":
			started = true
			_ = req.Reply(true, nil)
			s.serveToolSession(ctx, ch, "")
		case "exec":
			var payload struct{ Command string }
			if err := ssh.Unmarshal(req.Payload, &payload); err != nil {
				_ = req.Reply(false, nil)
				return
			}
			if !validExecCommand(payload.Command) {
				_ = req.Reply(true, nil)
				s.writeLine(ch, builder.Response{OK: false, Error: "nekono-pacman-broker has no shell; use ssh ... nekono-pacman-broker and send JSON tool requests on stdin"})
				s.sendExit(ch, 2)
				return
			}
			started = true
			_ = req.Reply(true, nil)
			s.serveToolSession(ctx, ch, payload.Command)
		case "subsystem":
			_ = req.Reply(false, nil)
		default:
			_ = req.Reply(false, nil)
		}
	}
}

func validExecCommand(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	switch cmd {
	case "", "nekono-pacman-broker", "/usr/local/bin/nekono-pacman-broker", "tool":
		return true
	}
	return false
}

func (s *Server) serveToolSession(ctx context.Context, ch ssh.Channel, _ string) {
	sessionCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		backend Backend
		beMu    sync.Mutex
	)
	closeBackend := func() {
		beMu.Lock()
		defer beMu.Unlock()
		if backend != nil {
			_ = backend.Close()
			backend = nil
		}
	}
	defer closeBackend()

	getBackend := func() (Backend, error) {
		beMu.Lock()
		defer beMu.Unlock()
		if backend != nil {
			return backend, nil
		}
		s.logf("spawning builder VM for session")
		b, err := s.factory(sessionCtx)
		if err != nil {
			return nil, err
		}
		backend = b
		return backend, nil
	}

	// Closing the channel (client disconnect / cancel) must unblock Scanner.
	go func() {
		<-sessionCtx.Done()
		closeBackend()
	}()

	sc := bufio.NewScanner(ch)
	sc.Buffer(make([]byte, 64<<10), builder.MaxRequestBytes)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req builder.Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.writeLine(ch, builder.Response{OK: false, Error: "invalid JSON request: " + err.Error()})
			continue
		}
		if req.Tool == "" {
			s.writeLine(ch, builder.Response{ID: req.ID, OK: false, Error: "tool is required"})
			continue
		}
		if strings.EqualFold(req.Tool, "ping") {
			s.writeLine(ch, builder.Response{ID: req.ID, OK: true, Summary: "pong (broker)"})
			continue
		}
		b, err := getBackend()
		if err != nil {
			s.writeLine(ch, builder.Response{ID: req.ID, OK: false, Error: "start builder VM: " + err.Error()})
			continue
		}
		callCtx := sessionCtx
		var cancelCall context.CancelFunc = func() {}
		if s.cfg.CallTimeout > 0 {
			callCtx, cancelCall = context.WithTimeout(sessionCtx, s.cfg.CallTimeout)
		}
		resp, err := b.Call(callCtx, req)
		cancelCall()
		if err != nil {
			s.writeLine(ch, builder.Response{ID: req.ID, OK: false, Error: err.Error()})
			continue
		}
		if resp.ID == "" {
			resp.ID = req.ID
		}
		s.writeLine(ch, resp)
	}
	if err := sc.Err(); err != nil && !errors.Is(err, io.EOF) {
		s.logf("session input ended: %v", err)
	}
	s.sendExit(ch, 0)
}

func (s *Server) writeLine(w io.Writer, resp builder.Response) {
	b, err := json.Marshal(resp)
	if err != nil {
		b, _ = json.Marshal(builder.Response{ID: resp.ID, OK: false, Error: "marshal failed"})
	}
	_, _ = w.Write(append(b, '\n'))
}

func (s *Server) sendExit(ch ssh.Channel, code uint32) {
	_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{Status: code}))
}

func loadAuthorizedKeys(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("broker: read authorized keys %s: %w", path, err)
	}
	m := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			return nil, fmt.Errorf("broker: parse authorized key %s: %w", path, err)
		}
		m[string(key.Marshal())] = true
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("broker: %s contains no public keys", path)
	}
	return m, nil
}

func loadOrCreateHostKey(path string) (ssh.Signer, error) {
	if b, err := os.ReadFile(path); err == nil {
		signer, perr := ssh.ParsePrivateKey(b)
		if perr != nil {
			return nil, fmt.Errorf("broker: parse host key %s: %w", path, perr)
		}
		return signer, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("broker: read host key %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(priv, "nekono-pacman-broker")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		return nil, fmt.Errorf("broker: write host key %s: %w", path, err)
	}
	signer, err := ssh.ParsePrivateKey(pem.EncodeToMemory(block))
	if err != nil {
		return nil, err
	}
	return signer, nil
}
