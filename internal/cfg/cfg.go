// Package cfg loads .agent/builder.json, the builder VM's tool settings.
package cfg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// Config is .agent/builder.json.
type Config struct {
	ExecTimeoutSec  int `json:"exec_timeout_sec"`
	BuildTimeoutSec int `json:"build_timeout_sec"`

	// DistServerPath is where the published repo is reachable anonymously
	// (pacman's Server line). Empty means "read /etc/pacman.conf".
	DistServerPath string `json:"dist_server_path"`

	// FetchAllowHosts extends the static allowlist of the fetch tool.
	FetchAllowHosts []string `json:"fetch_allow_hosts"`

	// Path is where this config was loaded from (for error messages).
	Path string `json:"-"`
}

// Default returns the built-in defaults (used before a config file exists and
// as the base for missing fields).
func Default() *Config {
	return &Config{
		ExecTimeoutSec:  300,
		BuildTimeoutSec: 6 * 60 * 60,
	}
}

// Load reads path (JSON, with //-comment lines allowed) over the defaults.
func Load(path string) (*Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := json.Unmarshal(stripComments(b), c); err != nil {
		return nil, fmt.Errorf("config %s: %w", path, err)
	}
	c.Path = path
	return c, nil
}

// stripComments drops whole-line // comments (the repo's config style) so the
// file can be documented without a JSONC dependency.
func stripComments(b []byte) []byte {
	var out []byte
	for _, line := range bytes.Split(b, []byte("\n")) {
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("//")) {
			continue
		}
		out = append(out, line...)
		out = append(out, '\n')
	}
	return out
}
