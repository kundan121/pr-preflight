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
	// A base picked from the docs can't be checked against the docs.
	expect(t, baseBranch(Input{Base: "develop", BaseOrigin: "documented target"}, []rules.Requirement{tb}), Manual, "assumed `develop` from the docs")
	two := tb
	two.Branch = "next"
	r := baseBranch(Input{Base: "develop", BaseOrigin: "documented target"}, []rules.Requirement{tb, two})
	if r.Status != Manual || !strings.Contains(strings.Join(r.Details, " "), "more than one branch") {
		t.Errorf("multiple documented branches: %s %q %v", r.Status, r.Summary, r.Details)
	}
}

func TestSignoff(t *testing.T) {
	dco := []rules.Requirement{req(rules.DCOSignoff, "sign off")}
	good := []gitrepo.Commit{{SHA: "aaaaaaaaaaaa", Subject: "one", Body: signed}}
	bad := append(good, gitrepo.Commit{SHA: "bbbbbbbbbbbb", Subject: "two", Body: "no trailer"},
		gitrepo.Commit{SHA: "cccccccccccc", Subject: "Merge branch 'main' into feature"})
	expect(t, signoff(Input{Commits: good}, dco), Pass, "the 1 commit is signed off")
	r := signoff(Input{Commits: bad, Base: "main", BaseRef: "upstream/main"}, dco)
	expect(t, r, Fail, "1 of 3 commits")
	if !strings.Contains(strings.Join(r.Details, "\n"), "bbbbbbbbbb two") {
		t.Errorf("details should list the unsigned commit: %v", r.Details)
	}
	// The fix hint uses the ref that was compared, not the bare branch name.
	if last := r.Details[len(r.Details)-1]; last != "Fix with: git rebase --signoff upstream/main" {
		t.Errorf("hint = %q", last)
	}
	// A merge with a custom message is still a merge (two parents).
	merge := []gitrepo.Commit{{SHA: "e", Subject: "sync with upstream", Parents: 2}}
	expect(t, signoff(Input{Commits: append(good, merge...)}, dco), Pass, "")
	expect(t, signoff(Input{}, dco), Manual, "no commits")
	// Counts of 1 read in the singular.
	expect(t, signoff(Input{Commits: good[:1]}, dco), Pass, "the 1 commit is signed off")
	expect(t, signoff(Input{Commits: []gitrepo.Commit{{SHA: "d", Subject: "x"}}}, dco), Fail, "1 of 1 commit has no Signed-off-by line")
	expect(t, signoff(Input{Commits: bad}, nil), Skip, "")
	// A "Signed-off-by" mention mid-sentence is not a trailer.
	expect(t, signoff(Input{Commits: []gitrepo.Commit{{SHA: "d", Subject: "x", Body: "remember Signed-off-by: later"}}}, dco), Fail, "")
}

func TestCommitFormat(t *testing.T) {
	conv := []rules.Requirement{req(rules.CommitFormat, "Commit messages must follow Conventional Commits.")}
	cs := []gitrepo.Commit{{SHA: "a", Subject: "feat(api): add x"}, {SHA: "b", Subject: "fix!: drop y"}}
	expect(t, commitFormat(Input{Commits: cs}, conv), Pass, "all 2 commits follow conventional-commit format")
	expect(t, commitFormat(Input{Commits: cs[:1]}, conv), Pass, "the 1 commit follows conventional-commit format")
	cs = append(cs, gitrepo.Commit{SHA: "c", Subject: "Update stuff"})
	expect(t, commitFormat(Input{Commits: cs}, conv), Fail, "1 commit doesn't follow")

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
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{"src/a.ts", ".changeset/README.md"}}, nil), Fail, "adds none")
	// Docs- or CI-only branches get a warning, not a failure.
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{"docs/x.md", ".github/workflows/ci.yml"}}, nil), Manual, "no source files")
	expect(t, changeset(Input{RepoDir: withDir, Changed: []string{"src/a.ts", ".changeset/brave-cat.md"}}, nil), Pass, ".changeset/brave-cat.md")
}

func TestPRTemplate(t *testing.T) {
	tmpl := sources.Source{Path: ".github/pull_request_template.md", Kind: sources.PRTemplate, Lines: strings.Split(
		"<!-- Thanks! -->\n## Summary\n<!-- what and why -->\n\n## Testing\nDescribe how you tested.\n\n- [ ] tests pass", "\n")}
	src := []sources.Source{tmpl}
	expect(t, prTemplate(Input{Sources: src}, nil), Manual, "pass --body")

	good := "## Summary\nAdds X because Y.\n\n## Testing\nRan `make test`.\n\n- [x] tests pass\n"
	expect(t, prTemplate(Input{Sources: src, Body: good, HasBody: true}, nil), Pass, "all 2 required template sections are filled in")

	unchanged := "## Summary\n<!-- what and why -->\n\n## Testing\nDescribe how you tested.\n\n- [ ] tests pass\n"
	r := prTemplate(Input{Sources: src, Body: unchanged, HasBody: true}, nil)
	expect(t, r, Fail, "2 of 2 required template sections")
	if !strings.Contains(strings.Join(r.Details, "\n"), "1 checklist box is still unticked.") {
		t.Errorf("unticked boxes not reported: %v", r.Details)
	}
	expect(t, prTemplate(Input{Sources: src, Body: "## summary:\nok\n", HasBody: true}, nil), Fail, "1 of 2")
	expect(t, prTemplate(Input{}, nil), Skip, "")
}

// Sections the template says can be removed are never a failure when they
// are left out or empty. Template text is from kestra, home-assistant and
// docker/cli (testdata/corpus).
func TestPRTemplateOptionalSections(t *testing.T) {
	kestra := "### Description\n<!-- What does this PR change? -->\n\n" +
		"### Frontend Checklist\n<!-- If this PR does not include any frontend changes, delete this entire section. -->\n- [ ] Type checking passes\n\n" +
		"### Backend Checklist\n<!-- If this PR does not include any backend changes, delete this entire section. -->\n- [ ] Tests pass\n"
	ha := "## Proposed change\n<!-- Describe the change -->\n\n## Breaking change\n<!-- Remove this section if this PR is NOT a breaking change. -->\n"
	docker := "**- What I did**\n\n## Description\n<!-- describe -->\n\n## Release notes (optional)\n<!-- one line -->\n"
	k8s := "#### What type of PR is this?\n<!-- Add one of the following kinds:\n/kind bug\n/kind feature\n\nOptionally add one or more of the following kinds if applicable:\n/kind flake\n-->\n\n#### What this PR does / why we need it:\n"
	haInfo := "## Proposed change\n<!-- Describe the change -->\n\n## Additional information\n<!-- Details are important, and help maintainers processing your PR. Please be sure to fill out additional details, if applicable. -->\n- This PR fixes or closes issue: fixes #\n"
	for _, tc := range []struct {
		name, tmpl, body string
		status           Status
		want             string
	}{
		{"kestra sections deleted", kestra, "### Description\nAdds retries.\n", Pass, "the 1 required template section is filled in; 2 optional left out"},
		{"kestra frontend empty", kestra, "### Description\nAdds retries.\n\n### Frontend Checklist\n\n### Backend Checklist\n- [x] Tests pass\n", Pass, `"Frontend Checklist"`},
		// Filled-in optional sections are never counted as required.
		{"kestra frontend empty summary", kestra, "### Description\nAdds retries.\n\n### Frontend Checklist\n\n### Backend Checklist\n- [x] Tests pass\n", Pass, "the 1 required template section is filled in; 1 optional filled in; 1 optional left out"},
		{"kestra all filled", kestra, "### Description\nAdds retries.\n\n### Frontend Checklist\n- [x] Type checking passes\n\n### Backend Checklist\n- [x] Tests pass\n", Pass, "the 1 required template section is filled in; 2 optional filled in"},
		{"kestra description empty", kestra, "### Description\n<!-- What does this PR change? -->\n", Fail, "1 of 1 required template section missing"},
		{"kestra description empty, backend ticked", kestra, "### Description\n<!-- What does this PR change? -->\n\n### Backend Checklist\n- [x] Tests pass\n", Fail, "1 of 1 required template section missing"},
		{"all sections optional", "## Screenshots (optional)\n\n## Notes (optional)\n", "Small fix.\n", Pass, "no required template sections; 2 optional left out"},
		{"home-assistant breaking change removed", ha, "## Proposed change\nFixes the sensor.\n", Pass, `"Breaking change"`},
		{"docker release notes removed", docker, "## Description\nFixes the flag.\n", Pass, `"Release notes (optional)"`},
		// "if applicable" in the body is about items inside a required section.
		{"kubernetes kind removed", k8s, "#### What this PR does / why we need it:\nFixes the flake.\n", Fail, `missing section "What type of PR is this?"`},
		{"home-assistant additional information removed", haInfo, "## Proposed change\nFixes the sensor.\n", Fail, `missing section "Additional information"`},
	} {
		r := prTemplate(tmplInput(tc.tmpl, tc.body), nil)
		if r.Status != tc.status || !strings.Contains(r.Summary+"\n"+strings.Join(r.Details, "\n"), tc.want) {
			t.Errorf("%s: %v %q %q, want %v containing %q", tc.name, r.Status, r.Summary, r.Details, tc.status, tc.want)
		}
	}
}

func tmplInput(tmpl, body string) Input {
	return Input{Sources: []sources.Source{{Kind: sources.PRTemplate, Path: ".github/pull_request_template.md",
		Lines: strings.Split(tmpl, "\n")}}, Body: body, HasBody: true}
}

func TestPRTemplateParentHeading(t *testing.T) {
	tmpl := "## Summary\n\n## Checklist\n### Tests\nDescribe tests\n"
	body := "## Summary\nFixed it\n## Checklist\n### Tests\nAdded unit test\n"
	expect(t, prTemplate(tmplInput(tmpl, body), nil), Pass, "all 2 required template sections are filled in")
}

func TestPRTemplateFencedHash(t *testing.T) {
	tmpl := "## Summary\n\n## How to test\n```sh\n# run the suite\nmake test\n```\n"
	body := "## Summary\nFixed it\n## How to test\nRan make test.\n```sh\n# not a heading either\n```\n"
	expect(t, prTemplate(tmplInput(tmpl, body), nil), Pass, "all 2 required template sections are filled in")
}

func TestPRTemplateCheckboxOnly(t *testing.T) {
	tmpl := "## Summary\n\n## Checklist\n- [ ] docs updated\n- [ ] changelog entry\n"
	body := "## Summary\nFixed it\n## Checklist\n- [ ] docs updated\n- [ ] changelog entry\n"
	r := prTemplate(tmplInput(tmpl, body), nil)
	expect(t, r, Manual, "1 of 2 required template sections is an untouched checklist")
	if !strings.Contains(strings.Join(r.Details, "\n"), "2 checklist boxes are still unticked") {
		t.Errorf("unticked count missing: %v", r.Details)
	}
}

func TestPRTemplateOneCheckbox(t *testing.T) {
	tmpl := "## Checklist\n- [ ] docs updated\n"
	r := prTemplate(tmplInput(tmpl, tmpl), nil)
	expect(t, r, Manual, "1 of 1 required template section is an untouched checklist; tick what applies")
}

func TestTestsTouched(t *testing.T) {
	tr := []rules.Requirement{req(rules.TestsRequired, "add tests")}
	expect(t, testsTouched(Input{Changed: []string{"README.md"}}, tr), Pass, "no source files")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go", "pkg/a_test.go"}}, tr), Pass, "1 source file and 1 test file changed")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go", "pkg/b.go", "pkg/a_test.go"}}, tr), Pass, "2 source files and 1 test file changed")
	expect(t, testsTouched(Input{Changed: []string{"src/a.ts", "src/a.spec.ts"}}, tr), Pass, "")
	expect(t, testsTouched(Input{Changed: []string{"lib/x.py", "tests/test_x.py"}}, tr), Pass, "")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go"}}, tr), Manual, "no test files")
	expect(t, testsTouched(Input{Changed: []string{"pkg/a.go"}}, nil), Skip, "")

	// The count is taken before the list is cut down for display.
	var many []string
	for _, n := range "abcdefghij" {
		many = append(many, "pkg/"+string(n)+".go")
	}
	r := testsTouched(Input{Changed: many}, tr)
	expect(t, r, Manual, "10 source files changed")
	if !strings.HasSuffix(r.Details[0], ", ...") {
		t.Errorf("list not cut: %q", r.Details[0])
	}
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
	// A template comment left in the body is not a disclosure.
	expect(t, aiDisclosure(Input{AIUsed: true, HasBody: true, Body: "## Summary\nFix crash.\n<!-- If you used AI tools, say which. -->\n"}, policy), Fail, "")
	// Ordinary words don't count.
	for _, b := range []string{"Fixes the cursor jumping when typing.", "Regenerated the generated code.", "Assisted by Bob."} {
		expect(t, aiDisclosure(Input{AIUsed: true, HasBody: true, Body: b}, policy), Fail, "")
	}
	for _, b := range []string{"AI-assisted: used Cursor IDE for the refactor.", "Drafted with ChatGPT.", "Parts written with an LLM."} {
		expect(t, aiDisclosure(Input{AIUsed: true, HasBody: true, Body: b}, policy), Pass, "")
	}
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

	// A closing ref to another repo doesn't close this repo's issue.
	own := Input{HasBody: true, Issue: 12, Slug: "acme/w"}
	own.Body = "Fixes other/repo#12"
	expect(t, linkedIssue(own, nil), Fail, "doesn't reference #12")
	own.Body = "Fixes acme/w#12"
	expect(t, linkedIssue(own, nil), Pass, "closes #12")
	own.Body = "Closes https://github.com/other/repo/issues/12"
	expect(t, linkedIssue(own, nil), Fail, "doesn't reference #12")
	own.Body = "Closes https://github.com/Acme/W/issues/12"
	expect(t, linkedIssue(own, nil), Pass, "closes #12")
	// Refs inside comments don't count.
	own.Body = "<!-- Fixes #12 -->"
	expect(t, linkedIssue(own, nil), Fail, "")
	// With --online, a closed issue or a PR number is reported.
	own.Body = "Fixes #12"
	own.IssueInfo = &github.Issue{Number: 12, State: "closed"}
	expect(t, linkedIssue(own, nil), Fail, "#12 is closed")
	own.IssueInfo = &github.Issue{Number: 12, State: "open", IsPR: true}
	expect(t, linkedIssue(own, nil), Fail, "is a pull request")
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
	closed := &github.Issue{Number: 7, State: "closed", Assignees: []string{"alice"}}
	expect(t, assignment(Input{Issue: 7, Online: true, IssueInfo: closed, User: "alice"}, as), Fail, "#7 is closed")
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
