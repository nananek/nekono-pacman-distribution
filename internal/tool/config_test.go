package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/nananek/nekono-pacman-distribution/internal/cfg"
)

// .agent/builder.json carries the builder VM's tool settings. It must load
// through cfg.Load, keep positive timeouts, and not grow back fields for the
// removed nekono-pacman-agent LLM loop (model, phases, ...).
func TestBuilderConfig(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".agent", "builder.json")
	c, err := cfg.Load(path)
	if err != nil {
		t.Fatalf("load builder.json: %v", err)
	}
	if c.ExecTimeoutSec <= 0 {
		t.Errorf("exec_timeout_sec = %d, want positive", c.ExecTimeoutSec)
	}
	if c.BuildTimeoutSec <= 0 {
		t.Errorf("build_timeout_sec = %d, want positive", c.BuildTimeoutSec)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read builder.json: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("parse builder.json: %v", err)
	}
	known := map[string]bool{
		"exec_timeout_sec":  true,
		"build_timeout_sec": true,
		"dist_server_path":  true,
		"fetch_allow_hosts": true,
	}
	for key := range raw {
		if !known[key] {
			t.Errorf("builder.json has unknown field %q", key)
		}
	}
}
