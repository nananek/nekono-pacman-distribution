// Package egress is the allowlist HTTP(S) proxy used by the builder VM.
//
// The builder VM has user-mode networking (10.0.2.0/24). Its cloud-init
// installs an nftables rule that drops every outbound packet except the local
// loopback, the slirp DNS resolver, and the proxy at 10.0.2.2:18080. The proxy
// itself runs in the broker container and only connects to hosts that appear
// in deploy/broker/egress-allowlist.txt or in a source= URL of the repo's
// PKGBUILDs.
//
// Plain HTTP and CONNECT (HTTPS) are supported. TLS is not intercepted: the
// proxy only sees the CONNECT hostname and relays bytes.
package egress

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// DefaultAllowedPorts are the only destination ports the proxy will dial.
var DefaultAllowedPorts = map[int]bool{80: true, 443: true, 8080: true, 8443: true}

// Config configures the proxy.
type Config struct {
	Addr          string
	AllowlistPath string
	RepoDir       string
	Logf          func(string, ...any)
}

// Proxy is an allowlist HTTP CONNECT proxy.
type Proxy struct {
	cfg Config
	ln  net.Listener
}

// New creates and binds a proxy listener.
func New(cfg Config) (*Proxy, error) {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:18080"
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("egress proxy listen %s: %w", cfg.Addr, err)
	}
	return &Proxy{cfg: cfg, ln: ln}, nil
}

// Addr returns the bound address.
func (p *Proxy) Addr() net.Addr { return p.ln.Addr() }

// Serve accepts proxy connections until ctx is cancelled or Close is called.
func (p *Proxy) Serve(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		_ = p.ln.Close()
	}()
	for {
		c, err := p.ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go p.handle(ctx, c)
	}
}

// Close closes the listener.
func (p *Proxy) Close() error { return p.ln.Close() }

func (p *Proxy) handle(ctx context.Context, c net.Conn) {
	defer c.Close()
	br := bufio.NewReaderSize(c, 64<<10)
	for {
		_ = c.SetDeadline(time.Now().Add(10 * time.Minute))
		req, err := http.ReadRequest(br)
		if err != nil {
			return
		}
		if req.Method == http.MethodConnect {
			target := req.Host
			if target == "" {
				target = req.URL.Host
			}
			if target == "" {
				target = req.RequestURI
			}
			if !p.AllowedTarget(target) {
				p.cfg.Logf("egress denied CONNECT %s", target)
				writeStatus(c, http.StatusForbidden)
				return
			}
			p.cfg.Logf("egress allow CONNECT %s", target)
			up, err := (&net.Dialer{Timeout: 30 * time.Second}).DialContext(ctx, "tcp", target)
			if err != nil {
				writeStatus(c, http.StatusBadGateway)
				return
			}
			if _, err := io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
				up.Close()
				return
			}
			done := make(chan struct{}, 2)
			go func() {
				_, _ = io.Copy(up, br)
				if cw, ok := up.(interface{ CloseWrite() error }); ok {
					_ = cw.CloseWrite()
				}
				done <- struct{}{}
			}()
			go func() {
				_, _ = io.Copy(c, up)
				if cw, ok := c.(interface{ CloseWrite() error }); ok {
					_ = cw.CloseWrite()
				}
				done <- struct{}{}
			}()
			<-done
			<-done
			up.Close()
			return
		}

		// Plain HTTP proxy request (absolute URI).
		hostport := req.URL.Host
		if hostport == "" {
			hostport = req.Host
		}
		if !p.AllowedTarget(hostport) {
			p.cfg.Logf("egress denied %s %s", req.Method, hostport)
			writeStatus(c, http.StatusForbidden)
			return
		}
		p.cfg.Logf("egress allow %s %s", req.Method, hostport)
		out := req.Clone(ctx)
		out.RequestURI = ""
		out.Header.Del("Proxy-Connection")
		out.Header.Del("Proxy-Authorization")
		// Some HTTP clients (e.g. axios 0.26 used by wasm-pack's
		// binary-install) send HTTPS URLs through an HTTP proxy as an
		// absolute-URI GET and then fail to follow the redirect because
		// follow-redirects tries TLS to the proxy. Follow redirects here
		// while re-checking every redirect target against the allowlist.
		resp, err := p.followRedirects(ctx, out)
		if err != nil {
			writeStatus(c, http.StatusBadGateway)
			return
		}
		_ = resp.Write(c)
		_ = resp.Body.Close()
		if req.Close || resp.Close {
			return
		}
	}
}

const maxProxyRedirects = 5

func (p *Proxy) followRedirects(ctx context.Context, req *http.Request) (*http.Response, error) {
	client := &http.Client{
		Transport:     http.DefaultTransport,
		CheckRedirect: p.checkRedirect,
	}
	return client.Do(req.WithContext(ctx))
}

func (p *Proxy) checkRedirect(next *http.Request, via []*http.Request) error {
	if len(via) >= maxProxyRedirects {
		return fmt.Errorf("stopped after %d redirects", maxProxyRedirects)
	}
	target := next.URL.Host
	if target == "" {
		target = next.Host
	}
	if !p.AllowedTarget(target) {
		p.cfg.Logf("egress denied redirect %s", target)
		return fmt.Errorf("redirect target %s is not allowed", target)
	}
	p.cfg.Logf("egress allow redirect %s", target)
	next.Header.Del("Proxy-Connection")
	next.Header.Del("Proxy-Authorization")
	return nil
}

func writeStatus(w io.Writer, code int) {
	_, _ = fmt.Fprintf(w, "HTTP/1.1 %d %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", code, http.StatusText(code))
}

// AllowedTarget validates a CONNECT target (host or host:port) against the
// static allowlist plus hosts declared in PKGBUILD source= lines under RepoDir.
func (p *Proxy) AllowedTarget(target string) bool {
	host, port, err := splitHostPort(target)
	if err != nil {
		return false
	}
	if !DefaultAllowedPorts[port] {
		return false
	}
	hosts := p.currentAllowlist()
	return hosts[strings.ToLower(strings.TrimSuffix(host, "."))]
}

func (p *Proxy) currentAllowlist() map[string]bool {
	hosts := map[string]bool{}
	if p.cfg.AllowlistPath != "" {
		if m, err := LoadAllowlist(p.cfg.AllowlistPath); err == nil {
			for h := range m {
				hosts[h] = true
			}
		}
	}
	if p.cfg.RepoDir != "" {
		for h := range SourceHostsFromRepo(p.cfg.RepoDir) {
			hosts[h] = true
		}
	}
	return hosts
}

func splitHostPort(target string) (string, int, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", 0, fmt.Errorf("empty target")
	}
	if !strings.Contains(target, ":") {
		return target, 443, nil
	}
	host, ps, err := net.SplitHostPort(target)
	if err != nil {
		return "", 0, err
	}
	port, err := net.LookupPort("tcp", ps)
	if err != nil || port <= 0 {
		return "", 0, fmt.Errorf("invalid port %q", ps)
	}
	return host, port, nil
}

// LoadAllowlist reads one hostname per line, ignoring blank lines and # comments.
func LoadAllowlist(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		h := strings.ToLower(strings.TrimSpace(line))
		h = strings.Trim(h, ".")
		if h == "" {
			continue
		}
		// Allow an optional ":port" suffix in the allowlist file; the host is
		// still port-checked by DefaultAllowedPorts.
		if host, _, err := net.SplitHostPort(h); err == nil {
			h = host
		}
		out[h] = true
	}
	return out, nil
}

var sourceURLRe = regexp.MustCompile(`https?://([A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?)`)

// SourceHostsFromRepo scans pkgs/*/PKGBUILD as plain text (never executes it)
// and returns the hostnames of source= URLs. These are added dynamically so
// makepkg can fetch the upstream tarballs declared by the reviewed PKGBUILD.
func SourceHostsFromRepo(repoDir string) map[string]bool {
	out := map[string]bool{}
	matches, _ := filepath.Glob(filepath.Join(repoDir, "pkgs", "*", "PKGBUILD"))
	sort.Strings(matches)
	for _, p := range matches {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(f, 1<<20))
		_ = f.Close()
		for _, m := range sourceURLRe.FindAllStringSubmatch(string(b), -1) {
			if len(m) == 2 {
				out[strings.ToLower(m[1])] = true
			}
		}
	}
	return out
}
