package tool

import "testing"

func TestParseUpstreamTitle(t *testing.T) {
	cases := []struct {
		title, pkg, ver string
		ok              bool
	}{
		{"[hermes-conduit-desktop-bin] upstream version: 1.1.11", "hermes-conduit-desktop-bin", "1.1.11", true},
		{"[joplin-desktop] upstream version: 3.7.24", "joplin-desktop", "3.7.24", true},
		{"[r-quick-share] upstream version: 0.11.5-beta.1", "r-quick-share", "0.11.5-beta.1", true},
		{"[pkg]  upstream version:   1.0", "pkg", "1.0", true},
		{"hermes-conduit-desktop-bin: update to 1.1.11", "", "", false},
		{"[pkg] upstream version:", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		pkg, ver, ok := ParseUpstreamTitle(c.title)
		if ok != c.ok || pkg != c.pkg || ver != c.ver {
			t.Errorf("ParseUpstreamTitle(%q) = (%q, %q, %v), want (%q, %q, %v)", c.title, pkg, ver, ok, c.pkg, c.ver, c.ok)
		}
	}
}

func TestPkgverFromText(t *testing.T) {
	cases := map[string]string{
		"pkgname=x\npkgver=1.1.11\npkgrel=1\n": "1.1.11",
		`pkgver="2.0_rc1"` + "\n":              "2.0_rc1",
		"pkgver=\n":                            "",
		"pkgver=$_ver\n":                       "",
		"# pkgver=9.9\npkgver=1.0\n":           "1.0",
	}
	for in, want := range cases {
		if got := pkgverFromText(in); got != want {
			t.Errorf("pkgverFromText(%q) = %q, want %q", in, got, want)
		}
	}
}

// cmpStub compares dotted numeric versions only, which is enough for the cases
// below and keeps the test free of pacman.
func cmpStub(a, b string) (int, bool) {
	if a == b {
		return 0, true
	}
	if a == "1.1.11" && b == "1.1.9" {
		return 1, true
	}
	if a == "1.1.9" && b == "1.1.11" {
		return -1, true
	}
	return 0, false
}

func TestPlanUpstreamCompletion(t *testing.T) {
	cases := []struct {
		name string
		f    upstreamFacts
		want string
		pr   int
	}{
		{
			name: "phase said ok, PR is open and mergeable -> merge it",
			f: upstreamFacts{Pkg: "p", Version: "1.1.11", IssueState: "OPEN", MasterPkgver: "1.1.8",
				PRs: []upstreamPR{{Number: 898, Mergeable: "MERGEABLE"}}},
			want: UpstreamMerge, pr: 898,
		},
		{
			name: "mergeable state not computed yet is still mergeable",
			f: upstreamFacts{Pkg: "p", Version: "2.0", IssueState: "OPEN", MasterPkgver: "1.0",
				PRs: []upstreamPR{{Number: 12, Mergeable: "UNKNOWN"}}},
			want: UpstreamMerge, pr: 12,
		},
		{
			name: "conflicting PR is left to a human",
			f: upstreamFacts{Pkg: "p", Version: "1.1.9", IssueState: "OPEN", MasterPkgver: "1.1.8",
				PRs: []upstreamPR{{Number: 892, Mergeable: "CONFLICTING"}}},
			want: UpstreamConflict, pr: 892,
		},
		{
			name: "master already at the version -> close the issue",
			f:    upstreamFacts{Pkg: "p", Version: "1.1.11", IssueState: "OPEN", MasterPkgver: "1.1.11"},
			want: UpstreamSatisfied,
		},
		{
			name: "master past the version (superseded) -> close the issue",
			f:    upstreamFacts{Pkg: "p", Version: "1.1.9", IssueState: "OPEN", MasterPkgver: "1.1.11"},
			want: UpstreamSatisfied,
		},
		{
			name: "master older than the version -> the phase must run",
			f:    upstreamFacts{Pkg: "p", Version: "1.1.11", IssueState: "OPEN", MasterPkgver: "1.1.8"},
			want: UpstreamUnfinished,
		},
		{
			name: "closed issue is done",
			f:    upstreamFacts{Pkg: "p", Version: "1.0", IssueState: "CLOSED", MasterPkgver: "1.0"},
			want: UpstreamClosed,
		},
		{
			name: "unparsable title is not acted on",
			f:    upstreamFacts{Version: "", IssueState: "OPEN", MasterPkgver: "1.0"},
			want: UpstreamUnparsed,
		},
	}
	for _, c := range cases {
		got := planUpstreamCompletion(c.f, cmpStub)
		if got.Action != c.want || got.PR != c.pr {
			t.Errorf("%s: got (%s, PR %d), want (%s, PR %d) [%s]", c.name, got.Action, got.PR, c.want, c.pr, got.Detail)
		}
	}
}

// A version comparison that cannot be computed must never be read as
// "superseded": closing an Issue on an unknown comparison would hide a bump.
func TestPlanUpstreamCompletionUnknownComparison(t *testing.T) {
	f := upstreamFacts{Pkg: "p", Version: "9.9", IssueState: "OPEN", MasterPkgver: "1.0",
		PRs: []upstreamPR{{Number: 5, Mergeable: "MERGEABLE"}}}
	got := planUpstreamCompletion(f, func(a, b string) (int, bool) { return 0, false })
	if got.Action != UpstreamMerge {
		t.Fatalf("unknown comparison must not supersede: got %s (%s)", got.Action, got.Detail)
	}
}
