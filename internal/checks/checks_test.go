package checks

import (
	"errors"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/github"
	"github.com/kundan121/pr-preflight/internal/gitrepo"
	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

func req(cat, text string) rules.Requirement {
	return rules.Requirement{Category: cat, Text: text, Evidence: []rules.Evidence{{File: "CONTRIBUTING.md", Line: 1, Quote: text}}}
}

func result(t *testing.T, rs []Result, name string) Result {
	t.Helper()
	for _, r := range rs {
		if r.Check == name {
			return r
		}
	}
	t.Fatalf("no result for %s", name)
	return Result{}
}

func expect(t *testing.T, r Result, st Status, summaryPart string) {
	t.Helper()
	if r.Status != st || !strings.Contains(r.Summary, summaryPart) {
		t.Errorf("%s: got %s %q, want %s containing %q (details %v)", r.Check, r.Status, r.Summary, st, summaryPart, r.Details)
	}
}

const signed = "Body.\n\nSigned-off-by: A B <a@example.com>"

func TestBaseBranch(t *testing.T) {
	tb := req(rules.TargetBranch, "PRs go against develop")
	tb.Branch = "develop"
	expect(t, baseBranch(Input{Base: "develop", BaseOrigin: "--base"}, []rules.Requirement{tb}), Pass, "docs name as a target")
	expect(t, baseBranch(Input{Base: "main", BaseOrigin: "--base"}, []rules.Requirement{tb}), Fail, "the docs name `develop`")
	expect(t, baseBranch(Input{Base: "main"}, nil), Skip, "don't name")
}

func TestSignoff(t *testing.T) {
	dco := []rules.Requirement{req(rules.DCOSignoff, "sign off")}
	good := []gitrepo.Commit{{SHA: "aaaaaaaaaaaa", Subject: "one", Body: signed}}
	bad := append(good, gitrepo.Commit{SHA: "bbbbbbbbbbbb", Subject: "two", Body: "no trailer"},
		gitrepo.Commit{SHA: "cccccccccccc", Subject: "Merge branch 'main' into feature"})
	expect(t, signoff(Input{Commits: good}, dco), Pass, "all 1 commits")
	r := signoff(Input{Commits: bad, Base: "main"}, dco)
	expect(t, r, Fail, "1 of 3 commits")
	if !strings.Contains(strings.Join(r.Details, "\n"), "bbbbbbbbbb two") {
		t.Errorf("details should list the unsigned commit: %v", r.Details)
	}
	expect(t, signoff(Input{}, dco), Manual, "no commits")
	expect(t, signoff(Input{Commits: bad}, nil), Skip, "")
	// A "Signed-off-by" mention mid-sentence is not a trailer.
	expect(t, signoff(Input{Commits: []gitrepo.Commit{{SHA: "d", Subject: "x", Body: "remember Signed-off-by: later"}}}, dco), Fail, "")
}

func TestCommitFormat(t *testing.T) {
	conv := []rules.Requirement{req(rules.CommitFormat, "Commit messages must follow Conventional Commits.")}
	cs := []gitrepo.Commit{{SHA: "a", Subject: "feat(api): add x"}, {SHA: "b", Subject: "fix!: drop y"}}
	expect(t, commitFormat(Input{Commits: cs}, conv), Pass, "conventional-commit format")
	cs = append(cs, gitrepo.Commit{SHA: "c", Subject: "Update stuff"})
	expect(t, commitFormat(Input{Commits: cs}, conv), Fail, "1 commits don't follow")

	limit := []rules.Requirement{req(rules.CommitFormat, "Commit messages must be in the imperative mood (max. 72 chars).")}
	long := []gitrepo.Commit{{SHA: "a", Subject: strings.Repeat("x", 73)}}
	expect(t, commitFormat(Input{Commits: long}, limit), Fail, "72-character")
	expect(t, commitFormat(Input{Commits: long[:0]}, limit), Manual, "no commits")

	style := []rules.Requirement{req(rules.CommitFormat, "Write good commit messages.")}
	expect(t, commitFormat(Input{Commits: cs}, style), Manual, "commit message style")
}

func TestChangeset(t *testing.T) {
	dir := t.TempDir()
	expect(t, changeset(Input{RepoDir: dir}, nil), Skip, "doesn't use changesets")
	expect(t, changeset(Input{RepoDir: dir}, []rules.Requirement{req(rules.Changeset, "add a changeset")}), Manual, "no .changeset/")

	withDir := t.TempDir()
	if err := mkdir(withDir + "/.changeset"); err != nil {
		t.Fatal(err)
	}
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{"src/a.ts"}}, nil), Fail, "adds none")
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{".changeset/README.md"}}, nil), Fail, "adds none")
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{"src/a.ts", ".changeset/brave-cat.md"}}, nil), Pass, ".changeset/brave-cat.md")
}

func TestPRTemplate(t *testing.T) {
	tmpl := sources.Source{Path: ".github/pull_request_template.md", Kind: sources.PRTemplate, Lines: strings.Split(
		"<!-- Thanks! -->\n## Summary\n<!-- what and why -->\n\n## Testing\nDescribe how you tested.\n\n- [ ] tests pass", "\n")}
	src := []sources.Source{tmpl}
	expect(t, prTemplate(Input{Sources: src}, nil), Manual, "pass --body")

	good := "## Summary\nAdds X because Y.\n\n## Testing\nRan `make test`.\n\n- [x] tests pass\n"
	expect(t, prTemplate(Input{Sources: src, Body: good, HasBody: true}, nil), Pass, "all 2 template sections")

	unchanged := "## Summary\n<!-- what and why -->\n\n## Testing\nDescribe how you tested.\n\n- [ ] tests pass\n"
	r := prTemplate(Input{Sources: src, Body: unchanged, HasBody: true}, nil)
	expect(t, r, Fail, "2 of 2 template sections")
	if !strings.Contains(strings.Join(r.Details, "\n"), "1 checklist boxes are still unticked") {
		t.Errorf("unticked boxes not reported: %v", r.Details)
	}
	expect(t, prTemplate(Input{Sources: src, Body: "## summary:\nok\n", HasBody: true}, nil), Fail, "1 of 2")
	expect(t, prTemplate(Input{}, nil), Skip, "")
}

func TestTestsTouched(t *testing.T) {
	tr := []rules.Requirement{req(rules.TestsRequired, "add tests")}
	expect(t, testsTouched(Input{Changed: []string{"README.md"}}, tr), Pass, "no source files")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go", "pkg/a_test.go"}}, tr), Pass, "1 source and 1 test")
	expect(t, testsTouched(Input{Changed: []string{"src/a.ts", "src/a.spec.ts"}}, tr), Pass, "")
	expect(t, testsTouched(Input{Changed: []string{"lib/x.py", "tests/test_x.py"}}, tr), Pass, "")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go"}}, tr), Manual, "no test files")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go"}}, nil), Skip, "")
}

func TestAIDisclosure(t *testing.T) {
	policy := []rules.Requirement{req(rules.AIDisclosure, "You must disclose any AI tools you used.")}
	soft := []rules.Requirement{req(rules.AIDisclosure, "If you are an AI raising this PR, include a cat joke.")}
	expect(t, aiDisclosure(Input{}, nil), Skip, "")
	expect(t, aiDisclosure(Input{}, soft), Manual, "has an AI policy")
	expect(t, aiDisclosure(Input{}, policy), Manual, "rerun with --ai-used")
	expect(t, aiDisclosure(Input{AIUsed: true}, policy), Manual, "pass --body")
	expect(t, aiDisclosure(Input{AIUsed: true, HasBody: true, Body: "Plain description."}, policy), Fail, "doesn't mention it")
	expect(t, aiDisclosure(Input{AIUsed: true, HasBody: true, Body: "Written with help from Claude Code."}, policy), Pass, "mentions AI use")
	// Without --ai-used, the tool never fails a contributor over disclosure.
	expect(t, aiDisclosure(Input{HasBody: true, Body: "Plain."}, policy), Manual, "")
}

func TestLinkedIssue(t *testing.T) {
	li := []rules.Requirement{req(rules.LinkedIssue, "Include Fixes #123")}
	expect(t, linkedIssue(Input{}, nil), Skip, "")
	expect(t, linkedIssue(Input{}, li), Manual, "pass --body")
	expect(t, linkedIssue(Input{HasBody: true, Body: "Fixes #42"}, li), Pass, "closing keyword")
	expect(t, linkedIssue(Input{HasBody: true, Body: "Closes https://github.com/acme/w/issues/42"}, li), Pass, "")
	expect(t, linkedIssue(Input{HasBody: true, Body: "See #42"}, li), Manual, "without a closing keyword")
	expect(t, linkedIssue(Input{HasBody: true, Body: "Nothing here"}, li), Fail, "has none")
	expect(t, linkedIssue(Input{HasBody: true, Body: "Fixes #42", Issue: 42}, nil), Pass, "closes #42")
	expect(t, linkedIssue(Input{HasBody: true, Body: "Fixes #41", Issue: 42}, nil), Fail, "doesn't reference #42")
	expect(t, linkedIssue(Input{HasBody: true, Body: "related to #42", Issue: 42}, nil), Manual, "mentions #42")
}

func TestAssignment(t *testing.T) {
	as := []rules.Requirement{req(rules.Assignment, "wait to be assigned")}
	expect(t, assignment(Input{}, nil), Skip, "")
	expect(t, assignment(Input{}, as), Manual, "pass --issue")
	expect(t, assignment(Input{Issue: 7}, as), Manual, "pass --online")
	expect(t, assignment(Input{Issue: 7, Online: true, IssueErr: errors.New("404")}, as), Manual, "couldn't look up")
	expect(t, assignment(Input{Issue: 7, Online: true}, as), Manual, "no GitHub remote")
	none := &github.Issue{Number: 7}
	mine := &github.Issue{Number: 7, Assignees: []string{"Alice"}}
	expect(t, assignment(Input{Issue: 7, Online: true, IssueInfo: none}, as), Fail, "no assignee")
	expect(t, assignment(Input{Issue: 7, Online: true, IssueInfo: mine}, as), Manual, "make sure that's you")
	expect(t, assignment(Input{Issue: 7, Online: true, IssueInfo: mine, User: "alice"}, as), Pass, "assigned to you")
	expect(t, assignment(Input{Issue: 7, Online: true, IssueInfo: mine, User: "bob"}, as), Fail, "not bob")
}

func TestRunAndManual(t *testing.T) {
	in := Input{RepoDir: t.TempDir(), Base: "main", Reqs: []rules.Requirement{
		req(rules.CLA, "Sign the CLA."), req(rules.Other, "Don't add yourself to AUTHORS."),
	}}
	rs := Run(in)
	expect(t, result(t, rs, rules.CLA), Manual, "CLA")
	if !strings.Contains(strings.Join(result(t, rs, rules.Other).Details, ""), "AUTHORS. (CONTRIBUTING.md:1)") {
		t.Errorf("other: details should cite the line")
	}
	if HasFailure(rs) {
		t.Error("nothing here should fail")
	}
	if !HasFailure([]Result{{Status: Fail}}) {
		t.Error("HasFailure missed a failure")
	}
}

func TestManualCapped(t *testing.T) {
	var reqs []rules.Requirement
	for i := 0; i < maxManualItems+3; i++ {
		reqs = append(reqs, req(rules.Other, "rule"))
	}
	r := result(t, Run(Input{RepoDir: t.TempDir(), Reqs: reqs}), rules.Other)
	if len(r.Details) != maxManualItems+1 || !strings.Contains(r.Details[maxManualItems], "and 3 more") {
		t.Errorf("manual list not capped: %d items, last %q", len(r.Details), r.Details[len(r.Details)-1])
	}
}
