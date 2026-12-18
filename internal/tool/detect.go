package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func parseJSONResult(res CmdResult) (map[string]any, error) {
	line := strings.TrimSpace(res.Stdout)
	if line == "" {
		return nil, fmt.Errorf("no JSON on stdout (rc=%d): %s", res.RC, errText(res))
	}
	if i := strings.LastIndexByte(line, '\n'); i >= 0 {
		line = line[i+1:]
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(line), &data); err != nil {
		return nil, fmt.Errorf("invalid JSON on stdout (rc=%d): %w: %s", res.RC, err, truncate(line, 200))
	}
	return data, nil
}

func sliceLen(v any) int {
	if a, ok := v.([]any); ok {
		return len(a)
	}
	return 0
}

// CheckUpstreamTool runs bin/check-upstream (nvchecker detection vs PKGBUILD).
func CheckUpstreamTool(env *Env) *Func {
	return &Func{
		Name:   "check_upstream",
		Desc:   "Run local daily-ops detection `bin/check-upstream`: compare nvchecker upstream versions against each PKGBUILD pkgver and create deterministic upstream-version Issues (idempotent). Set dry_run=true to report updates without creating Issues. Returns updates/created/skipped/failed lists.",
		Params: obj(`"dry_run":{"type":"boolean","description":"detect and report only; do not create GitHub Issues"}`),
		Mutates: true,
		Run: func(ctx context.Context, raw json.RawMessage) (Result, error) {
			var a struct {
				DryRun bool `json:"dry_run"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return Result{}, err
			}
			args := []string{"--json"}
			if a.DryRun {
				args = append(args, "--dry-run")
			}
			res := run(ctx, env.RepoRoot, time.Hour, "bin/check-upstream", args...)
			data, err := parseJSONResult(res)
			if err != nil {
				return Result{}, fmt.Errorf("check_upstream: %w", err)
			}
			env.J.Emit("check_upstream", map[string]any{
				"dry_run": a.DryRun,
				"updates": sliceLen(data["updates"]),
				"created": sliceLen(data["created"]),
				"skipped": sliceLen(data["skipped"]),
				"failed":  sliceLen(data["failed"]),
				"rc":      res.RC,
			})
			summary := fmt.Sprintf("check_upstream dry_run=%v updates=%d created=%d skipped=%d failed=%d rc=%d",
				a.DryRun, sliceLen(data["updates"]), sliceLen(data["created"]),
				sliceLen(data["skipped"]), sliceLen(data["failed"]), res.RC)
			if e, _ := data["error"].(string); e != "" {
				summary += " error=" + e
			}
			return Result{Summary: summary, Data: data}, nil
		},
	}
}

// CheckDepsTool runs bin/check-deps (Arch dep-version detection + finished PRs).
func CheckDepsTool(env *Env) *Func {
	return &Func{
		Name:   "check_deps",
		Desc:   "Run local daily-ops detection `bin/check-deps`: compare each pkgs/<pkg>/.deps.lock against current Arch official-repo versions and create signed, complete pkgrel-bump PRs (idempotent). Set dry_run=true to report changes without editing/committing/pushing. Requires clean master synced with origin.",
		Params: obj(`"dry_run":{"type":"boolean","description":"detect and report only; do not commit/push/create PRs"}`),
		Mutates: true,
		Run: func(ctx context.Context, raw json.RawMessage) (Result, error) {
			var a struct {
				DryRun bool `json:"dry_run"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return Result{}, err
			}
			args := []string{"--json"}
			if a.DryRun {
				args = append(args, "--dry-run")
			}
			res := run(ctx, env.RepoRoot, 2*time.Hour, "bin/check-deps", args...)
			data, err := parseJSONResult(res)
			if err != nil {
				return Result{}, fmt.Errorf("check_deps: %w", err)
			}
			entries := data["entries"]
			created, skipped, failed := 0, 0, 0
			if list, ok := entries.([]any); ok {
				for _, v := range list {
					m, _ := v.(map[string]any)
					switch m["status"] {
					case "created":
						created++
					case "skipped":
						skipped++
					case "failed":
						failed++
					}
				}
			}
			env.J.Emit("check_deps", map[string]any{
				"dry_run": a.DryRun,
				"entries": sliceLen(entries),
				"created": created,
				"skipped": skipped,
				"failed":  failed,
				"rc":      res.RC,
			})
			summary := fmt.Sprintf("check_deps dry_run=%v entries=%d created=%d skipped=%d failed=%d rc=%d",
				a.DryRun, sliceLen(entries), created, skipped, failed, res.RC)
			if e, _ := data["error"].(string); e != "" {
				summary += " error=" + e
			}
			return Result{Summary: summary, Data: data}, nil
		},
	}
}
