package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/nananek/nekono-pacman-distribution/internal/phase"
	"github.com/nananek/nekono-pacman-distribution/internal/tool"
)

// runState is what the report is built from. Everything here is a structured
// fact gathered by Go, not prose produced by the model.
type runState struct {
	Preflight   map[string]any  `json:"preflight"`
	Detect      map[string]any  `json:"detect,omitempty"`
	Deps        map[string]any  `json:"deps,omitempty"`
	Triage      []*phaseOutcome `json:"triage,omitempty"`
	Upstream    []*phaseOutcome `json:"upstream,omitempty"`
	BuildPlan   tool.BuildPlan  `json:"build_plan"`
	BuildPhase  *phaseOutcome   `json:"build_phase,omitempty"`
	BuildVerify map[string]any  `json:"build_verify,omitempty"`
	PubPhase    *phaseOutcome   `json:"publish_phase,omitempty"`
	DistVerify  map[string]any  `json:"dist_verify,omitempty"`
	Status      string          `json:"status"`
	Notes       []string        `json:"notes,omitempty"`
}

type phaseOutcome struct {
	Phase      string              `json:"phase"`
	Item       string              `json:"item,omitempty"`
	Status     string              `json:"status"`
	Summary    string              `json:"summary"`
	Escalated  string              `json:"escalated,omitempty"`
	Steps      int                 `json:"steps"`
	Tokens     int                 `json:"tokens"`
	Completion *tool.UpstreamState `json:"completion,omitempty"`
}

func cmdRun(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	cfgPath := fs.String("config", "agent/agent.json", "path to agent config")
	repo := fs.String("repo", ".", "repository root")
	skipDetect := fs.Bool("skip-detect", false, "skip bin/check-upstream and bin/check-deps")
	skipTriage := fs.Bool("skip-triage", false, "do not process bot pkgrel PRs")
	skipUpstream := fs.Bool("skip-upstream", false, "do not process upstream version Issues")
	skipBuild := fs.Bool("skip-build", false, "do not run the build phase")
	skipPublish := fs.Bool("skip-publish", false, "do not run the publish phase")
	dryRun := fs.Bool("dry-run", false, "plan only: no triage/upstream/build/publish")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, _, err := setup(ctx, []string{"-config", *cfgPath, "-repo", *repo})
	if err != nil {
		return err
	}

	st := &runState{}

	// Phase 0 (deterministic): preflight state. No model call: every decision
	// the driver takes from it is a rule, not a judgement.
	pf, err := tool.PreflightTool(a.env).Run(ctx, json.RawMessage(`{}`))
	if err != nil {
		return err
	}
	st.Preflight, _ = pf.Data.(map[string]any)
	buildHost, _ := st.Preflight["build_host"].(bool)
	publishState, _ := st.Preflight["publish"].(string)
	a.j.Human("\n== preflight: branch=%v build_host=%v publish=%v", st.Preflight["branch"], buildHost, publishState)

	// Phase 0.5: detection (deterministic, idempotent entrypoints).
	if !*skipDetect {
		if data, res, derr := tool.ExecJSON(ctx, a.root, time.Hour, "bin/check-upstream", "--json"); derr != nil {
			st.Notes = append(st.Notes, fmt.Sprintf("check-upstream failed (rc=%d)", res.RC))
			a.j.Emit("warn", map[string]any{"stage": "detect", "msg": "check-upstream failed", "rc": res.RC})
		} else {
			st.Detect = data
			if res.RC != 0 {
				st.Notes = append(st.Notes, fmt.Sprintf("check-upstream rc=%d: %v", res.RC, data["error"]))
			}
			for _, it := range items(data["created"]) {
				st.Notes = append(st.Notes, fmt.Sprintf("detect: created upstream Issue %v (%v)", it["pkg"], it["title"]))
			}
			a.j.Emit("detect", map[string]any{"stage": "upstream", "rc": res.RC, "created": lenList(data["created"]), "skipped": lenList(data["skipped"])})
		}
		if data, res, derr := tool.ExecJSON(ctx, a.root, 2*time.Hour, "bin/check-deps", "--json"); derr != nil {
			st.Notes = append(st.Notes, fmt.Sprintf("check-deps failed (rc=%d)", res.RC))
			a.j.Emit("warn", map[string]any{"stage": "detect", "msg": "check-deps failed", "rc": res.RC})
		} else {
			st.Deps = data
			if res.RC != 0 {
				st.Notes = append(st.Notes, fmt.Sprintf("check-deps rc=%d: %v", res.RC, data["error"]))
			}
			for _, it := range items(data["entries"]) {
				if it["status"] == "created" {
					st.Notes = append(st.Notes, fmt.Sprintf("detect: created PR for %v (%v)", it["pkg"], it["branch"]))
				}
			}
			a.j.Emit("detect", map[string]any{"stage": "deps", "rc": res.RC, "entries": lenList(data["entries"])})
		}
	}

	escalations := 0

	// Phase 1: one triage run per bot pkgrel PR. The list starts from preflight
	// (open deps/* PRs); detect runs before this phase and can open new ones, so
	// it is re-read here (the upstream phase below does the same).
	if !*skipTriage && !*dryRun {
		botPRs := items(st.Preflight["bot_prs"])
		if createdDeps(st.Deps) > 0 {
			if res, rerr := tool.BotPRList(ctx, a.env); rerr == nil {
				botPRs = res
			} else {
				st.Notes = append(st.Notes, fmt.Sprintf("triage: re-read of bot PRs failed (%v), using the preflight list", rerr))
			}
		}
		for _, it := range botPRs {
			number := intOf(it["number"])
			head := strOf(it["headRefName"])
			title := strOf(it["title"])
			item := fmt.Sprintf("#%d %s", number, head)
			if number == 0 || head == "" {
				continue
			}
			task := fmt.Sprintf("phase: triage\nrepository: %s\n\n対象 PR: #%d (head=%s) %q\nこの 1 本だけを処理してください。他の PR には触れないでください。",
				a.root, number, head, title)
			out, rerr := a.runPhaseTask(ctx, "triage", task)
			oc := toOutcome(out)
			oc.Item = item
			st.Triage = append(st.Triage, oc)
			if out.Status == "harness_gap" {
				// Same rule as upstream: skip the item, never the run.
				escalations++
				st.Notes = append(st.Notes, fmt.Sprintf("triage %s: harness gap, skipped (%s)", item, out.Summary))
				continue
			}
			if rerr != nil || out.Status == "failed" {
				st.Status = "failed_at_triage"
				st.Notes = append(st.Notes, fmt.Sprintf("triage %s: %s", item, out.Summary))
				return finishRun(a, st)
			}
			if out.Status != "ok" {
				escalations++
				st.Notes = append(st.Notes, fmt.Sprintf("triage %s: %s (%s)", item, out.Status, out.Summary))
			}
		}
	}

	// Phase 2: one upstream run per open upstream Issue (re-read after detect).
	if !*skipUpstream && !*dryRun {
		issues := items(st.Preflight["upstream_issues"])
		if data, ok := st.Detect["created"]; ok && lenList(data) > 0 {
			// detect just opened Issues; re-read so they are included.
			if res, rerr := tool.GHIssueList(ctx, a.env); rerr == nil {
				issues = res
			}
		}
		for _, it := range issues {
			number := intOf(it["number"])
			title := strOf(it["title"])
			if number == 0 {
				continue
			}
			// Deterministic precheck. An Issue whose version master already
			// carries needs no phase at all: either a later release superseded
			// it (#891 was still open after #898 bumped to 1.1.11) or a previous
			// run merged the PR and never closed the Issue. Running the phase on
			// those burns a whole model session to re-conclude "already done".
			if handled, pst := tool.UpstreamPrecheck(ctx, a.env, number); handled {
				item := fmt.Sprintf("#%d", number)
				st.Upstream = append(st.Upstream, &phaseOutcome{
					Phase: "upstream", Item: item, Status: "skipped",
					Summary: pst.Detail, Completion: &pst,
				})
				st.Notes = append(st.Notes, fmt.Sprintf("upstream %s: skipped (%s; %s)", item, pst.Action, pst.Detail))
				a.j.Emit("upstream_precheck", map[string]any{"issue": number, "action": pst.Action, "detail": pst.Detail})
				a.j.Human("\n== upstream %s: skipped (%s)", item, pst.Action)
				continue
			}
			task := fmt.Sprintf("phase: upstream\nrepository: %s\n\n対象 Issue: #%d %q\nこの 1 本だけを処理してください。他の Issue には触れないでください。",
				a.root, number, title)
			out, rerr := a.runPhaseTask(ctx, "upstream", task)
			oc := toOutcome(out)
			oc.Item = fmt.Sprintf("#%d", number)
			st.Upstream = append(st.Upstream, oc)
			if out.Status == "harness_gap" {
				// A missing tool is a bug in the harness, not a reason to
				// abandon the day: record it, skip this item, keep going so
				// build/publish still run. The gap stays visible in the notes
				// and in st.Upstream/N.BuildPlan instead of killing the run.
				escalations++
				st.Notes = append(st.Notes, fmt.Sprintf("upstream #%d: harness gap, skipped (%s)", number, out.Summary))
				continue
			}
			if rerr != nil || out.Status == "failed" {
				st.Status = "failed_at_upstream"
				st.Notes = append(st.Notes, fmt.Sprintf("upstream #%d: %s", number, out.Summary))
				return finishRun(a, st)
			}
			if out.Status != "ok" {
				escalations++
				st.Notes = append(st.Notes, fmt.Sprintf("upstream #%d: %s (%s)", number, out.Status, out.Summary))
			}
			if rerr == nil && out.Status == "ok" {
				// finish(ok) means "the bump is acceptable", not "the work
				// landed": the phase repeatedly opened the PR and stopped there
				// (#891, #893). Merging an already-approved pkg/* PR and closing
				// the Issue is mechanical, so the driver does it and verifies it.
				cst, cerr := tool.UpstreamComplete(ctx, a.env, number)
				oc.Completion = &cst
				a.j.Emit("upstream_complete", map[string]any{"issue": number, "action": cst.Action, "pr": cst.PR, "detail": cst.Detail})
				switch cst.Action {
				case tool.UpstreamMerged:
					st.Notes = append(st.Notes, fmt.Sprintf("upstream #%d: merged PR #%d (master %s, pkgver %s)", number, cst.PR, cst.Commit, cst.MasterPkgver))
					a.j.Human("\n== upstream #%d: harness merged PR #%d", number, cst.PR)
				case tool.UpstreamClosedByAgent, tool.UpstreamClosed:
					st.Notes = append(st.Notes, fmt.Sprintf("upstream #%d: already satisfied (%s)", number, cst.Detail))
				default:
					escalations++
					msg := fmt.Sprintf("upstream #%d: phase said ok but the item is not complete (%s; %s)", number, cst.Action, cst.Detail)
					if cerr != nil {
						msg += fmt.Sprintf(" [%v]", cerr)
					}
					st.Notes = append(st.Notes, msg)
				}
			}
		}
	}

	// Phase 3: build plan — computed after triage/upstream so their merges are
	// included. Both phases may leave HEAD on a PR branch (they check one out to
	// review or fix it) and build/publish only accept committed master, so get
	// back to master first: otherwise build_plan reports a capability gap and the
	// merged packages of this run never get built.
	restoreMaster(ctx, a, st, "build")

	planRes, perr := tool.BuildPlanTool(a.env).Run(ctx, json.RawMessage(`{}`))
	if perr != nil {
		st.Status = "failed_at_build"
		st.Notes = append(st.Notes, "build_plan: "+perr.Error())
		return finishRun(a, st)
	}
	if p, ok := planRes.Data.(tool.BuildPlan); ok {
		st.BuildPlan = p
	}

	pending := len(st.BuildPlan.Pending)
	built := 0
	if pending > 0 && buildHost && !*skipBuild && !*dryRun {
		out, rerr := a.runPhase(ctx, "build")
		st.BuildPhase = toOutcome(out)
		if rerr != nil || out.Status != "ok" {
			st.Status = "failed_at_build"
			st.Notes = append(st.Notes, "build phase did not finish ok: "+out.Summary)
			return finishRun(a, st)
		}
		// Deterministic verification: the model's claim is not the criterion.
		args, _ := json.Marshal(map[string]any{"pkgs": st.BuildPlan.Pending})
		vr, verr := tool.BuildVerifyTool(a.env).Run(ctx, args)
		if verr != nil {
			return verr
		}
		st.BuildVerify, _ = vr.Data.(map[string]any)
		if ok, _ := st.BuildVerify["ok"].(bool); !ok {
			st.Status = "build_verify_failed"
			st.Notes = append(st.Notes, "artifact verification failed (see build_verify.checks)")
			return finishRun(a, st)
		}
		built = pending
	} else if pending > 0 && !buildHost {
		st.Notes = append(st.Notes, "not a build host: build/publish must run on the build host")
	}

	// Phase 4: publish. Run it when we built something, or when preflight
	// found local db/sig differing from the published copy (retire / repo-add).
	needPublish := (built > 0 || publishState == "pending") && !*skipPublish && !*dryRun
	if needPublish {
		out, rerr := a.runPhase(ctx, "publish")
		st.PubPhase = toOutcome(out)
		if rerr != nil || out.Status != "ok" {
			st.Status = "failed_at_publish"
			st.Notes = append(st.Notes, "publish phase did not finish ok: "+out.Summary)
			return finishRun(a, st)
		}
		files := append([]string{"nekono.db.tar.gz", "nekono.db.tar.gz.sig"}, builtFiles(a.root, st.BuildPlan)...)
		args, _ := json.Marshal(map[string]any{"files": files})
		vr, verr := tool.DistVerifyTool(a.env).Run(ctx, args)
		if verr != nil {
			return verr
		}
		st.DistVerify, _ = vr.Data.(map[string]any)
		if ok, _ := st.DistVerify["ok"].(bool); !ok {
			st.Status = "dist_verify_failed"
			st.Notes = append(st.Notes, "published files do not match the local repo (see dist_verify.checks)")
			return finishRun(a, st)
		}
	}

	if st.Status == "" {
		if escalations > 0 {
			st.Status = "ok_with_escalations"
		} else {
			st.Status = "ok"
		}
	}
	return finishRun(a, st)
}

// restoreMaster brings HEAD back to master after a phase that may have checked
// a PR branch out, and records what it moved away from. A failure is only a
// note: requireCleanMaster reports the gap with the phase's own tool name when
// build_plan runs.
func restoreMaster(ctx context.Context, a *app, st *runState, stage string) {
	branch, rerr := tool.RestoreMaster(ctx, a.env)
	switch {
	case rerr != nil:
		st.Notes = append(st.Notes, fmt.Sprintf("%s: cannot restore master (%s)", stage, rerr))
		a.j.Emit("warn", map[string]any{"stage": stage, "msg": "cannot restore master", "detail": rerr.Error()})
	case branch != "":
		st.Notes = append(st.Notes, fmt.Sprintf("%s: restored HEAD from %s to master", stage, branch))
		a.j.Emit("restore_master", map[string]any{"stage": stage, "from": branch})
		a.j.Human("\n== %s: HEAD %s -> master", stage, branch)
	}
}

func toOutcome(o phase.Outcome) *phaseOutcome {
	return &phaseOutcome{
		Phase: o.Phase, Status: o.Status, Summary: o.Summary,
		Escalated: o.Escalated, Steps: o.Steps, Tokens: o.Usage.TotalTokens,
	}
}

// createdDeps counts the deps/* PRs bin/check-deps opened in this run.
func createdDeps(d map[string]any) int {
	n := 0
	for _, it := range items(d["entries"]) {
		if strOf(it["status"]) == "created" {
			n++
		}
	}
	return n
}

func lenList(v any) int {
	if a, ok := v.([]any); ok {
		return len(a)
	}
	return 0
}

// items normalises a decoded JSON array into []map[string]any.
func items(v any) []map[string]any {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func intOf(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	}
	return 0
}

func strOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// builtFiles lists the package files that exist for the planned packages.
func builtFiles(root string, plan tool.BuildPlan) []string {
	dir := filepath.Join(root, "repo", "x86_64")
	var out []string
	for _, p := range plan.Pending {
		matches, _ := filepath.Glob(filepath.Join(dir, p.Pkg+"-"+p.Version+"-*.pkg.tar.zst"))
		for _, m := range matches {
			base := filepath.Base(m)
			out = append(out, base, base+".sig")
		}
	}
	sort.Strings(out)
	return out
}

// finishRun prints the deterministic report (Phase 5) and journals it.
func finishRun(a *app, st *runState) error {
	a.j.Emit("report", map[string]any{
		"status": st.Status, "notes": st.Notes,
		"triage": len(st.Triage), "upstream": len(st.Upstream),
		"pending": len(st.BuildPlan.Pending), "cascade": len(st.BuildPlan.Cascade),
		"retire": st.BuildPlan.Retire,
	})
	b, _ := json.Marshal(st)
	fmt.Fprintln(os.Stdout, string(b))

	fmt.Fprintf(os.Stderr, "\n== run %s\n", st.Status)
	for _, o := range st.Triage {
		fmt.Fprintf(os.Stderr, "   triage   %-28s %-12s %s\n", o.Item, o.Status, firstLine(o.Summary))
	}
	for _, o := range st.Upstream {
		fmt.Fprintf(os.Stderr, "   upstream %-28s %-12s %s\n", o.Item, o.Status, firstLine(o.Summary))
		if o.Completion != nil && o.Completion.Action != "" {
			fmt.Fprintf(os.Stderr, "   └ complete %-20s %s\n", o.Completion.Action, o.Completion.Detail)
		}
	}
	fmt.Fprintf(os.Stderr, "   build: pending=%d cascade=%d retire=%v\n", len(st.BuildPlan.Pending), len(st.BuildPlan.Cascade), st.BuildPlan.Retire)
	if st.BuildVerify != nil {
		fmt.Fprintf(os.Stderr, "   build_verify: ok=%v\n", st.BuildVerify["ok"])
	}
	if st.DistVerify != nil {
		fmt.Fprintf(os.Stderr, "   dist_verify: ok=%v\n", st.DistVerify["ok"])
	}
	for _, n := range st.Notes {
		fmt.Fprintf(os.Stderr, "   note: %s\n", n)
	}
	if st.Status != "ok" && st.Status != "ok_with_escalations" {
		return fmt.Errorf("run finished with status %s", st.Status)
	}
	return nil
}

func firstLine(s string) string {
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}
