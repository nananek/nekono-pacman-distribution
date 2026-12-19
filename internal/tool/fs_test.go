package tool

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/nananek/nekono-pacman-distribution/internal/journal"
)

// Adding a new package starts with writing pkgs/<pkg>/PKGBUILD before the
// directory exists, so fs_write must create the parent -- but only inside
// the managed set: anything outside pkgs/<pkg>/{PKGBUILD,REVIEW.md,.SRCINFO,
// .deps.lock} stays refused, directory creation included.
func TestFSWriteCreatesNewPackageDir(t *testing.T) {
	dir := t.TempDir()
	env := &Env{RepoRoot: dir, J: journal.New(io.Discard, io.Discard)}
	write := func(path, content string) error {
		t.Helper()
		args, _ := json.Marshal(map[string]any{"path": path, "content": content})
		_, err := FSWriteTool(env).Run(context.Background(), args)
		return err
	}

	if err := write("pkgs/newpkg/PKGBUILD", "pkgname=newpkg\n"); err != nil {
		t.Fatalf("writing a new package's PKGBUILD: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "pkgs", "newpkg", "PKGBUILD"))
	if err != nil {
		t.Fatalf("PKGBUILD not created: %v", err)
	}
	if string(got) != "pkgname=newpkg\n" {
		t.Fatalf("PKGBUILD content = %q", got)
	}

	// The other managed files work in the now-existing directory too.
	if err := write("pkgs/newpkg/REVIEW.md", "# review\n"); err != nil {
		t.Fatalf("writing REVIEW.md: %v", err)
	}

	for _, path := range []string{
		"pkgs/newpkg/install.sh",
		"pkgs/newpkg/sub/PKGBUILD",
		"pkgs/PKGBUILD",
		"README.md",
		"../pkgs/newpkg/PKGBUILD",
		"pkgs/../README.md",
	} {
		if err := write(path, "x"); err == nil {
			t.Errorf("fs_write %q must be refused", path)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "pkgs", "newpkg", "sub")); !os.IsNotExist(err) {
		t.Errorf("refused write must not create directories, stat err = %v", err)
	}
}
