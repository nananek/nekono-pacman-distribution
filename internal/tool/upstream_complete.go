package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The upstream phase is the one place where the model's judgement is followed by
// an irreversible step (merge) that it can simply skip: it created the PR,
// called finish(ok) and the Issue stayed open (2026-12-05 #891, 2026-12-06
// #893). The upstream_complete tool therefore re-checks the item itself, from
// gh + the tree, and finishes what the phase left undone. Nothing here decides
// *whether* a bump is acceptable -- that is the judgement review, which must
// have happened before the tool is called -- only whether the already-approved
// work actually landed. It touches nothing step_merge + gh_issue could not,
// but confines itself to the one PR (pkg/<pkg>-<ver>) the Issue names.

// upstreamTitleRe matches the mechanical titles bin/check-upstream creates.
var upstreamTitleRe = regexp.MustCompile(`^\[([^\]]+)\]\s+upstream version:\s*(\S+)\s*$`)

// ParseUpstreamTitle extracts (pkg, version) from "[<pkg>] upstream version: <ver>".
func ParseUpstreamTitle(title string) (pkg, ver string, ok bool) {
	m := upstreamTitleRe.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

var pkgverRe = regexp.MustCompile(`(?m)^pkgver="?([^"\s$]+)`)

func pkgverFromText(s string) string {
	m := pkgverRe.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// vercmp is pacman's version comparator. ok=false when it is not installed, in
// which case callers must not draw conclusions from a version comparison.
var vercmp = func(a, b string) (int, bool) {
	res := run(context.Background(), "", 30*time.Second, "vercmp", a, b)
	if res.RC != 0 {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(res.Stdout))
	if err != nil {
		return 0, false
	}
	switch {
	case n < 0:
		return -1, true
	case n > 0:
		return 1, true
	}
	return 0, true
}

// upstreamPR is the part of an open PR the decision needs.
type upstreamPR struct {
	Number    int    `json:"number"`
	Mergeable string `json:"mergeable"`
}

// upstreamFacts is everything the decision reads; nothing in it is a model claim.
type upstreamFacts struct {
	Pkg          string
	Version      string
	IssueState   string // gh's OPEN / CLOSED, "" when unreadable
	MasterPkgver string // pkgver= in pkgs/<pkg>/PKGBUILD on master
	PRs          []upstreamPR
}

// upstreamPlan is what to do for one upstream Issue, decided without the model.
type upstreamPlan struct {
	Action string
	PR     int
	Detail string
}

const (
	// UpstreamUnparsed: the Issue title is not "[<pkg>] upstream version: <ver>".
	UpstreamUnparsed = "unparsed"
	// UpstreamClosed: the Issue is already CLOSED; the item is done.
	UpstreamClosed = "closed"
	// UpstreamSatisfied: master already carries this version (or newer); the
	// Issue is stale and should be closed without doing any work.
	UpstreamSatisfied = "satisfied"
	// UpstreamMerge: an approved-path PR for this exact version is open and
	// mergeable, so Go finishes the item with bin/step-merge.
	UpstreamMerge = "merge"
	// UpstreamConflict: the PR exists but conflicts; rebasing is not a harness
	// operation, so the item stays with a human/model.
	UpstreamConflict = "conflict"
	// UpstreamUnfinished: the phase said ok but there is neither a merged nor an
	// open PR for this version.
	UpstreamUnfinished = "unfinished"
	// UpstreamMerged / UpstreamClosedByHarness / UpstreamMergeFailed are the
	// post-action states recorded in the run report.
	UpstreamMerged        = "merged"
	UpstreamClosedByAgent = "closed-by-harness"
	UpstreamMergeFailed   = "merge-failed"
)

// planUpstreamCompletion maps the facts to an action. Pure: the comparator is a
// parameter so the tests do not need pacman.
func planUpstreamCompletion(f upstreamFacts, cmp func(a, b string) (int, bool)) upstreamPlan {
	if f.Pkg == "" || f.Version == "" {
		return upstreamPlan{Action: UpstreamUnparsed, Detail: "title is not '[<pkg>] upstream version: <ver>'"}
	}
	if f.IssueState == "CLOSED" {
		return upstreamPlan{Action: UpstreamClosed, Detail: "issue is closed"}
	}
	// master already has this version (or a newer one): nothing to bump. This is
	// the "the Issue was superseded by a later release" case, and also the case
	// of a previous run that merged the PR but never closed the Issue.
	if f.MasterPkgver != "" {
		if f.MasterPkgver == f.Version {
			return upstreamPlan{Action: UpstreamSatisfied, Detail: fmt.Sprintf("master is already at %s", f.MasterPkgver)}
		}
		if c, ok := cmp(f.MasterPkgver, f.Version); ok && c > 0 {
			return upstreamPlan{Action: UpstreamSatisfied, Detail: fmt.Sprintf("master is at %s, newer than %s", f.MasterPkgver, f.Version)}
		}
	}
	var conflict *upstreamPR
	for i, pr := range f.PRs {
		if pr.Mergeable == "CONFLICTING" {
			if conflict == nil {
				conflict = &f.PRs[i]
			}
			continue
		}
		return upstreamPlan{Action: UpstreamMerge, PR: pr.Number, Detail: fmt.Sprintf("PR #%d is open (%s)", pr.Number, mergeableOrUnknown(pr.Mergeable))}
	}
	if conflict != nil {
		return upstreamPlan{Action: UpstreamConflict, PR: conflict.Number, Detail: fmt.Sprintf("PR #%d conflicts with master", conflict.Number)}
	}
	return upstreamPlan{Action: UpstreamUnfinished, Detail: "no open pkg/" + f.Pkg + "-" + f.Version + " PR and master is not at that version"}
}

func mergeableOrUnknown(s string) string {
	if s == "" {
		return "mergeable unknown"
	}
	return s
}

// UpstreamState is what the driver reports for one Issue.
type UpstreamState struct {
	Issue        int    `json:"issue"`
	Pkg          string `json:"pkg,omitempty"`
	Version      string `json:"version,omitempty"`
	IssueState   string `json:"issue_state,omitempty"`
	MasterPkgver string `json:"master_pkgver,omitempty"`
	PR           int    `json:"pr,omitempty"`
	Action       string `json:"action"`
	Detail       string `json:"detail,omitempty"`
	Commit       string `json:"commit,omitempty"`
}

// readUpstreamFacts gathers the decision inputs. Errors are returned as a
// partially filled struct plus error; callers treat an error as "leave the item
// alone" rather than as a reason to stop the run.
func readUpstreamFacts(ctx context.Context, env *Env, issue int) (upstreamFacts, error) {
	f := upstreamFacts{}
	res := run(ctx, env.RepoRoot, execTimeout(env), "gh", "issue", "view", strconv.Itoa(issue),
		"--json", "state,title")
	if res.RC != 0 {
		return f, fmt.Errorf("gh issue view %d: %s", issue, errText(res))
	}
	var iv struct {
		State string `json:"state"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &iv); err != nil {
		return f, fmt.Errorf("gh issue view %d: %w", issue, err)
	}
	f.IssueState = iv.State
	pkg, ver, ok := ParseUpstreamTitle(iv.Title)
	if !ok {
		return f, nil
	}
	f.Pkg, f.Version = pkg, ver

	// pkgver from master, not from the working tree: a phase may have left HEAD
	// on some other branch, and the answer must be about master.
	if pv := run(ctx, env.RepoRoot, execTimeout(env), "git", "show", "master:pkgs/"+pkg+"/PKGBUILD"); pv.RC == 0 {
		f.MasterPkgver = pkgverFromText(pv.Stdout)
	}

	head := "pkg/" + pkg + "-" + ver
	pl := run(ctx, env.RepoRoot, execTimeout(env), "gh", "pr", "list", "--state", "open",
		"--limit", "100", "--json", "number,headRefName,mergeable")
	if pl.RC != 0 {
		return f, fmt.Errorf("gh pr list: %s", errText(pl))
	}
	var prs []struct {
		Number      int    `json:"number"`
		HeadRefName string `json:"headRefName"`
		Mergeable   string `json:"mergeable"`
	}
	if err := json.Unmarshal([]byte(pl.Stdout), &prs); err != nil {
		return f, fmt.Errorf("gh pr list: %w", err)
	}
	for _, pr := range prs {
		if pr.HeadRefName == head {
			f.PRs = append(f.PRs, upstreamPR{Number: pr.Number, Mergeable: pr.Mergeable})
		}
	}
	return f, nil
}

// UpstreamComplete finishes one upstream item: merge the approved PR of this
// exact version, then make sure the Issue is closed. It never creates a PR and
// never touches a PR that is not pkg/<pkg>-<ver>. Re-running it is a no-op once
// the Issue is closed or master carries the version.
func UpstreamComplete(ctx context.Context, env *Env, issue int) (UpstreamState, error) {
	st := UpstreamState{Issue: issue}
	f, err := readUpstreamFacts(ctx, env, issue)
	st.Pkg, st.Version, st.IssueState, st.MasterPkgver = f.Pkg, f.Version, f.IssueState, f.MasterPkgver
	if err != nil {
		st.Action = "check-error"
		st.Detail = err.Error()
		return st, err
	}
	p := planUpstreamCompletion(f, vercmp)
	st.Action, st.PR, st.Detail = p.Action, p.PR, p.Detail

	switch p.Action {
	case UpstreamMerge:
		res := run(ctx, env.RepoRoot, buildTimeout(env), "bin/step-merge", strconv.Itoa(p.PR))
		if res.RC != 0 {
			st.Action = UpstreamMergeFailed
			st.Detail = fmt.Sprintf("bin/step-merge %d: rc=%d: %s", p.PR, res.RC, strings.TrimSpace(tail(res.Stdout+res.Stderr, 10)))
			return st, nil
		}
		st.Action = UpstreamMerged
		if head := run(ctx, env.RepoRoot, execTimeout(env), "git", "rev-parse", "--short", "master"); head.RC == 0 {
			st.Commit = strings.TrimSpace(head.Stdout)
		}
		if pv := run(ctx, env.RepoRoot, execTimeout(env), "git", "show", "master:pkgs/"+f.Pkg+"/PKGBUILD"); pv.RC == 0 {
			st.MasterPkgver = pkgverFromText(pv.Stdout)
		}
		// The PR body is the model's text; do not rely on it carrying "Closes #N".
		if f.IssueState != "CLOSED" {
			comment := fmt.Sprintf("PR #%d (`pkg/%s-%s`) を merge しました (master %s, pkgver=%s)。\n\nこのコメントは daily-ops の決定的な完了チェックによるものです。",
				p.PR, f.Pkg, f.Version, st.Commit, st.MasterPkgver)
			if cerr := closeUpstreamIssue(ctx, env, issue, comment); cerr != nil {
				st.Detail += fmt.Sprintf("; merge ok but close failed: %v", cerr)
			} else {
				st.IssueState = "CLOSED"
			}
		}
	case UpstreamSatisfied:
		comment := fmt.Sprintf("master の `pkgs/%s/PKGBUILD` は既に pkgver=%s です (%s)。この Issue の bump は不要のため閉じます。",
			f.Pkg, f.MasterPkgver, p.Detail)
		if cerr := closeUpstreamIssue(ctx, env, issue, comment); cerr != nil {
			st.Detail += fmt.Sprintf("; close failed: %v", cerr)
			return st, nil
		}
		st.Action = UpstreamClosedByAgent
	}
	return st, nil
}

func closeUpstreamIssue(ctx context.Context, env *Env, issue int, comment string) error {
	res := run(ctx, env.RepoRoot, execTimeout(env), "gh", "issue", "close", strconv.Itoa(issue), "--comment", comment)
	if res.RC != 0 {
		return fmt.Errorf("gh issue close %d: %s", issue, errText(res))
	}
	return nil
}

// UpstreamCompleteTool exposes UpstreamComplete as the upstream_complete tool:
// the caller passes only the Issue number and every fact (pkg, version, master
// pkgver, open PR) is re-read from gh + git, so there is no model claim to
// trust. Judgement review of the bump must have happened already, exactly as
// for step_merge: with a mergeable pkg/<pkg>-<ver> PR open, this merges it.
func UpstreamCompleteTool(env *Env) *Func {
	return &Func{
		Name:    "upstream_complete",
		Desc:    "Deterministically finish one '[<pkg>] upstream version: <ver>' Issue: re-read the Issue, master pkgver and open PRs; if a mergeable pkg/<pkg>-<ver> PR is open, merge it via bin/step-merge and close the Issue; if master already carries that version or newer, close the Issue (action closed-by-harness); otherwise (unparsed/conflict/unfinished/closed) report without acting. Judgement review must have happened already. Returns {issue, pkg, version, issue_state, master_pkgver, pr, action, detail, commit} with action one of merged/closed-by-harness/merge-failed/satisfied/closed/conflict/unfinished/unparsed.",
		Params:  obj(`"issue":{"type":"integer","description":"upstream Issue number"}`, "issue"),
		Mutates: true,
		Run: func(ctx context.Context, raw json.RawMessage) (Result, error) {
			var a struct {
				Issue int `json:"issue"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return Result{}, err
			}
			if a.Issue <= 0 {
				return Result{}, fmt.Errorf("upstream_complete: issue must be a positive Issue number")
			}
			st, err := UpstreamComplete(ctx, env, a.Issue)
			env.J.Emit("upstream_complete", map[string]any{
				"issue": st.Issue, "pkg": st.Pkg, "version": st.Version,
				"action": st.Action, "pr": st.PR, "detail": st.Detail,
			})
			if err != nil {
				return Result{}, err
			}
			return Result{
				Summary: fmt.Sprintf("upstream #%d %s %s: %s", st.Issue, st.Pkg, st.Version, st.Action),
				Data:    st,
			}, nil
		},
	}
}
