package tool

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/nananek/nekono-pacman-distribution/internal/journal"
)

// An empty verification list must be an error, not a vacuous ok: "verified
// nothing, all good" reads as a check that passed. dist_verify is the one
// exception in shape: files alone and retired alone are both meaningful,
// so only both-empty is refused.
func TestVerifyToolsRejectEmptyLists(t *testing.T) {
	env := &Env{RepoRoot: t.TempDir(), J: journal.New(io.Discard, io.Discard)}
	cases := []struct {
		name string
		tool *Func
		args map[string]any
	}{
		{"build_verify empty pkgs", BuildVerifyTool(env), map[string]any{"pkgs": []any{}}},
		{"build_verify missing pkgs", BuildVerifyTool(env), map[string]any{}},
		{"signing_verify empty sig_paths", SigningVerifyTool(env), map[string]any{"sig_paths": []string{}}},
		{"dist_verify both empty", DistVerifyTool(env), map[string]any{"files": []string{}, "retired": []string{}}},
		{"dist_verify both missing", DistVerifyTool(env), map[string]any{}},
	}
	for _, c := range cases {
		args, _ := json.Marshal(c.args)
		if _, err := c.tool.Run(context.Background(), args); err == nil {
			t.Errorf("%s: empty verification list must be an error", c.name)
		}
	}
}
