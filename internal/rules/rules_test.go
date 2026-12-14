package rules

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kundan121/pr-preflight/internal/groundtruth"
	"github.com/kundan121/pr-preflight/internal/sources"
)

func prose(kind sources.Kind, body string) []sources.Source {
	return []sources.Source{{Path: "CONTRIBUTING.md", Kind: kind, Lines: strings.Split(body, "\n")}}
}

func cats(reqs []Requirement) []string {
	var out []string
	for _, r := range reqs {
		out = append(out, r.Category)
	}
	return out
}

func TestCategories(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{"All commits must include a Signed-off-by line.", DCOSignoff},
		{"Please sign the Contributor License Agreement.", CLA},
		{"Add a changeset with `npx changeset`.", Changeset},
		{"PRs should be opened against the develop branch.", TargetBranch},
		{"Commit messages must follow Conventional Commits.", CommitFormat},
		{"Please squash your commits before review.", CommitHygiene},
		{"Open an issue first before starting work on a feature.", IssueFirst},
		{"Comment on the issue and wait to be assigned.", Assignment},
		{"Include `Fixes #123` in the PR description.", LinkedIssue},
		{"You must disclose any use of AI tools.", AIDisclosure},
		{"Please fill in the PR template.", PRTemplate},
		{"Keep pull requests small and focused.", PRScope},
		{"Add tests for your change.", TestsRequired},
		{"Update the documentation when you change behaviour.", DocsRequired},
		{"Run `gofmt` before committing.", LintFormat},
		{"Make sure `yarn test` passes.", TestCommands},
		{"CI must pass before we merge.", CIGreen},
	}
	for _, tt := range tests {
		got := categories(tt.line)
		if !slices.Contains(got, tt.want) {
			t.Errorf("%q: got %v, want it to include %s", tt.line, got, tt.want)
		}
	}
	for _, line := range []string{"Thanks for your interest in the project.", "We use Go 1.23."} {
		if got := categories(line); len(got) != 0 {
			t.Errorf("%q: expected no category, got %v", line, got)
		}
	}
}

func TestExtractProse(t *testing.T) {
	body := strings.Join([]string{
		"# Contributing",              // 1
		"Thanks for helping out.",     // 2 not a rule
		"",                            // 3
		"## Pull requests",            // 4
		"PRs go against `develop`.",   // 5 strong category, no normative word: still reported
		"You must sign off commits.",  // 6
		"Any PR should involve:",      // 7 lead-in
		"- a short summary",           // 8 template-ish list item -> pr-template
		"- an entry in AUTHORS",       // 9 list item under lead-in -> other
		"```",                         // 10
		"git commit -s -m 'must fix'", // 11 inside a fence: ignored
		"```",                         // 12
		"## History",                  // 13
		"The project should be fun.",  // 14 normative but not in a rules section: no "other"
	}, "\n")
	reqs := Extract(prose(sources.Contributing, body), Options{DefaultBranch: "main"})
	byLine := map[int][]string{}
	for _, r := range reqs {
		for _, e := range r.Evidence {
			byLine[e.Line] = append(byLine[e.Line], r.Category)
		}
	}
	if !slices.Contains(byLine[5], TargetBranch) {
		t.Errorf("line 5: want target-branch, got %v", byLine[5])
	}
	if !slices.Contains(byLine[6], DCOSignoff) {
		t.Errorf("line 6: want dco-signoff, got %v", byLine[6])
	}
	if !slices.Contains(byLine[8], PRTemplate) {
		t.Errorf("line 8: want pr-template, got %v", byLine[8])
	}
	if !slices.Contains(byLine[9], Other) {
		t.Errorf("line 9: want other (list under a normative lead-in), got %v", byLine[9])
	}
	for _, n := range []int{2, 11, 14} {
		if len(byLine[n]) != 0 {
			t.Errorf("line %d: want nothing, got %v", n, byLine[n])
		}
	}
	for _, r := range reqs {
		if r.Category == TargetBranch {
			if r.Branch != "develop" || !strings.Contains(r.Note, `"develop" differs from the default branch "main"`) {
				t.Errorf("target branch: got branch %q note %q", r.Branch, r.Note)
			}
			if r.Check != "auto" {
				t.Errorf("target-branch should be auto-checkable")
			}
		}
		if r.ID == "" || len(r.Evidence) == 0 || r.Evidence[0].Quote == "" {
			t.Errorf("requirement without id or evidence: %+v", r)
		}
	}
}

func TestExtractTemplateHeadings(t *testing.T) {
	body := "<!-- Thanks! -->\n## Summary\n\n## How did you test this?\n"
	reqs := Extract(prose(sources.PRTemplate, body), Options{})
	var heads []string
	for _, r := range reqs {
		if r.Category == PRTemplate && strings.HasPrefix(r.Text, "Fill in the PR template section:") {
			heads = append(heads, strings.TrimPrefix(r.Text, "Fill in the PR template section: "))
		}
	}
	if !slices.Equal(heads, []string{"Summary", "How did you test this?"}) {
		t.Errorf("template sections: got %v", heads)
	}
}

func TestExtractMergesWrappedLines(t *testing.T) {
	body := "## Commits\nYou must add a Signed-off-by line\nto every commit (the DCO sign-off).\n"
	reqs := Extract(prose(sources.Contributing, body), Options{})
	var dco []Requirement
	for _, r := range reqs {
		if r.Category == DCOSignoff {
			dco = append(dco, r)
		}
	}
	if len(dco) != 1 || len(dco[0].Evidence) != 2 {
		t.Fatalf("want one dco requirement with 2 evidence lines, got %+v", dco)
	}
}

func TestExtractConfig(t *testing.T) {
	srcs := []sources.Source{
		{Path: ".changeset/config.json", Kind: sources.Changeset, Lines: []string{"", "{"}},
		{Path: ".github/dco.yml", Kind: sources.DCO, Lines: []string{"require:"}},
		{Path: "cla.json", Kind: sources.CLA, Lines: []string{"{}"}},
		{Path: "commitlint.config.js", Kind: sources.Commitlint, Lines: []string{"module.exports = {}"}},
		{Path: ".husky/commit-msg", Kind: sources.GitHooks, Lines: []string{"#!/bin/sh", "npx commitlint --edit"}},
		{Path: ".husky/pre-commit", Kind: sources.GitHooks, Lines: []string{"npx lint-staged"}},
		{Path: ".github/workflows/ci.yml", Kind: sources.Workflow, Lines: []string{"on: pull_request"}},
	}
	reqs := Extract(srcs, Options{})
	got := cats(reqs)
	want := []string{Changeset, DCOSignoff, CommitFormat, CLA, CommitFormat}
	if !slices.Equal(got, want) {
		t.Errorf("config rules: got %v, want %v", got, want)
	}
	if reqs[0].Evidence[0].Line != 2 {
		t.Errorf("config evidence should cite the first non-empty line, got %d", reqs[0].Evidence[0].Line)
	}
}

func TestMatches(t *testing.T) {
	r := Requirement{Category: CLA, Evidence: []Evidence{{File: "a.md", Line: 10}}}
	g := func(cat, file string, line int) groundtruth.Requirement {
		return groundtruth.Requirement{Category: cat, Evidence: []groundtruth.Evidence{{File: file, Line: line}}}
	}
	cases := []struct {
		g    groundtruth.Requirement
		want bool
	}{
		{g(CLA, "a.md", 10), true},
		{g(CLA, "a.md", 13), true},
		{g(CLA, "a.md", 7), true},
		{g(CLA, "a.md", 14), false},
		{g(CLA, "b.md", 10), false},
		{g(DCOSignoff, "a.md", 10), false},
	}
	for _, c := range cases {
		if got := Matches(r, c.g); got != c.want {
			t.Errorf("Matches(%+v) = %v, want %v", c.g, got, c.want)
		}
	}
}

func TestScoreRepo(t *testing.T) {
	gt := &groundtruth.Repo{Repo: "x", Requirements: []groundtruth.Requirement{
		{ID: "x-01", Category: CLA, Evidence: []groundtruth.Evidence{{File: "a.md", Line: 1}}},
		{ID: "x-02", Category: DCOSignoff, Evidence: []groundtruth.Evidence{{File: "a.md", Line: 20}}},
	}}
	reqs := []Requirement{
		{Category: CLA, Evidence: []Evidence{{File: "a.md", Line: 2}}},
		{Category: Other, Evidence: []Evidence{{File: "a.md", Line: 5}}},
	}
	s := ScoreRepo(reqs, gt)
	if s.Found != 1 || s.Correct != 1 || s.Recall() != 0.5 || s.Precision() != 0.5 || !slices.Equal(s.Missed, []string{"x-02"}) {
		t.Errorf("unexpected score %+v", s)
	}
}

func TestBranchOf(t *testing.T) {
	tests := []struct{ line, want string }{
		{"PRs should be opened against the `develop` branch.", "develop"},
		{"Pull requests must be cleanly rebased on top of master without multiple branches.", "master"},
		{"Run `gh pr create --base origin/main` when you open it.", "main"},
		{"Use --base upstream/develop.", "develop"},
		// Not branches (from the PR #2 review):
		{"Please open your PR against the main repository.", ""},
		{"Test your change against the dev server first.", ""},
		{"This was verified against the `next@canary` release.", ""},
		{"Changes are made against the main `rust-lang/rust` repository.", ""},
		{"e2e: Runs against `next dev`, `next start`, and deployed to Vercel.", ""},
	}
	for _, tt := range tests {
		if got := branchOf(tt.line); got != tt.want {
			t.Errorf("branchOf(%q) = %q, want %q", tt.line, got, tt.want)
		}
		hasCat := slices.Contains(categories(tt.line), TargetBranch)
		if hasCat != (tt.want != "") {
			t.Errorf("%q: target-branch category = %v, want %v", tt.line, hasCat, tt.want != "")
		}
	}
}

func TestBaseFlagNoFalseNote(t *testing.T) {
	body := "## Pull requests\nOpen it with `gh pr create --base origin/main`.\n"
	for _, r := range Extract(prose(sources.Contributing, body), Options{DefaultBranch: "main"}) {
		if r.Note != "" {
			t.Errorf("unexpected note %q on %q", r.Note, r.Text)
		}
	}
}

func TestTruncateKeepsUTF8(t *testing.T) {
	line := "You must " + strings.Repeat("a", maxText-10) + "\u00e9 and more text after it"
	reqs := Extract(prose(sources.Contributing, "## Pull requests\n"+line), Options{})
	if len(reqs) == 0 {
		t.Fatal("no requirement extracted")
	}
	for _, r := range reqs {
		if !utf8.ValidString(r.Text) || !utf8.ValidString(r.Evidence[0].Quote) {
			t.Errorf("invalid UTF-8 after truncation: text %q quote %q", r.Text, r.Evidence[0].Quote)
		}
	}
	if got := truncate("a\u00e9", 2); got != "a" {
		t.Errorf("truncate split a rune: %q", got)
	}
}
