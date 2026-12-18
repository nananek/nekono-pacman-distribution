package egress

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestAllowlistAndSourceHosts(t *testing.T) {
	dir := t.TempDir()
	allow := filepath.Join(dir, "allow.txt")
	if err := os.WriteFile(allow, []byte("# comment\nGitHub.com\npypi.org:443\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	if err := os.MkdirAll(filepath.Join(repo, "pkgs", "foo"), 0o755); err != nil {
		t.Fatal(err)
	}
	pkgbuild := `source=("foo-1.tar.gz::https://downloads.example.org/foo-1.tar.gz" "bar::https://cdn.example.net/bar.tgz")`
	if err := os.WriteFile(filepath.Join(repo, "pkgs", "foo", "PKGBUILD"), []byte(pkgbuild), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := New(Config{Addr: "127.0.0.1:0", AllowlistPath: allow, RepoDir: repo})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	for _, ok := range []string{"github.com:443", "pypi.org:443", "downloads.example.org:443", "cdn.example.net:443", "github.com"} {
		if !p.AllowedTarget(ok) {
			t.Errorf("expected %q to be allowed", ok)
		}
	}
	for _, bad := range []string{"evil.example:443", "github.com:22", "127.0.0.1:80", ""} {
		if p.AllowedTarget(bad) {
			t.Errorf("expected %q to be denied", bad)
		}
	}
	hosts := SourceHostsFromRepo(repo)
	if !hosts["downloads.example.org"] || !hosts["cdn.example.net"] {
		t.Fatalf("source hosts: %v", hosts)
	}
	// Allowlist comments/suffix parsing.
	m, err := LoadAllowlist(allow)
	if err != nil {
		t.Fatal(err)
	}
	if !m["github.com"] || !m["pypi.org"] || len(m) != 2 {
		t.Fatalf("allowlist: %v", m)
	}
}

func TestRedirectAllowlistChecks(t *testing.T) {
	dir := t.TempDir()
	allow := filepath.Join(dir, "allow.txt")
	if err := os.WriteFile(allow, []byte("github.com\nrelease-assets.githubusercontent.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := New(Config{Addr: "127.0.0.1:0", AllowlistPath: allow})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	allowed, _ := http.NewRequest("GET", "https://release-assets.githubusercontent.com/asset", nil)
	if err := p.checkRedirect(allowed, []*http.Request{{}}); err != nil {
		t.Errorf("allowed redirect rejected: %v", err)
	}
	denied, _ := http.NewRequest("GET", "https://evil.example/asset", nil)
	if err := p.checkRedirect(denied, []*http.Request{{}}); err == nil {
		t.Error("redirect to a host outside the allowlist must be rejected")
	}
	tooMany := make([]*http.Request, maxProxyRedirects)
	if err := p.checkRedirect(allowed, tooMany); err == nil {
		t.Error("redirect loop must be rejected")
	}
}

func TestSplitHostPort(t *testing.T) {
	cases := map[string]int{"host": 443, "host:80": 80, "host:8080": 8080}
	for in, want := range cases {
		_, p, err := splitHostPort(in)
		if err != nil || p != want {
			t.Errorf("%s: p=%d err=%v", in, p, err)
		}
	}
	if _, _, err := splitHostPort("host:notaport"); err == nil {
		t.Error("expected error")
	}
}
