// Package checks tests a branch against the requirements a repo wrote down.
// A check only passes or fails when it can be decided from git and the PR
// body. Everything else is reported as "manual", with the lines to read.
package checks

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/kundan121/pr-preflight/internal/github"
	"github.com/kundan121/pr-preflight/internal/gitrepo"
	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

// Status of one check.
type Status string

// Statuses. Skip means the repo has no such rule, so the check doesn't apply.
const (
	Pass   Status = "pass"
	Fail   Status = "fail"
	Manual Status = "manual"
	Skip   Status = "skip"
)

// Result is the outcome of one check.
type Result struct {
	Check    string           `json:"check"`
	Status   Status           `json:"status"`
	Summary  string           `json:"summary"`
	Details  []string         `json:"details,omitempty"`
	Evidence []rules.Evidence `json:"evidence,omitempty"`
}

// Input is everything the checks look at.
type Input struct {
	RepoDir    string
	Reqs       []rules.Requirement
	Sources    []sources.Source
	Base       string // branch compared against
	BaseOrigin string // "--base", "documented target" or "default branch"
	Commits    []gitrepo.Commit
	Changed    []string
	Body       string
	HasBody    bool
	AIUsed     bool
	Issue      int
	Online     bool
	IssueInfo  *github.Issue
	IssueErr   error
	User       string
}

// Run runs every check in a fixed order.
func Run(in Input) []Result {
	by := map[string][]rules.Requirement{}
	for _, r := range in.Reqs {
		by[r.Category] = append(by[r.Category], r)
	}
	results := []Result{
		baseBranch(in, by[rules.TargetBranch]),
		signoff(in, by[rules.DCOSignoff]),
		commitFormat(in, by[rules.CommitFormat]),
		changeset(in, by[rules.Changeset]),
		prTemplate(in, by[rules.PRTemplate]),
		testsTouched(in, by[rules.TestsRequired]),
		aiDisclosure(in, by[rules.AIDisclosure]),
		linkedIssue(in, by[rules.LinkedIssue]),
		assignment(in, by[rules.Assignment]),
	}
	results = append(results, manualOnly(by)...)
	return results
}

// HasFailure reports whether any result failed.
func HasFailure(rs []Result) bool {
	for _, r := range rs {
		if r.Status == Fail {
			return true
		}
	}
	return false
}

func evidenceOf(reqs []rules.Requirement) []rules.Evidence {
	var out []rules.Evidence
	for _, r := range reqs {
		out = append(out, r.Evidence...)
	}
	return out
}

func skip(name, why string) Result {
	return Result{Check: name, Status: Skip, Summary: why}
}

func baseBranch(in Input, reqs []rules.Requirement) Result {
	const name = "base-branch"
	var documented []string
	var ev []rules.Evidence
	seen := map[string]bool{}
	for _, r := range reqs {
		if r.Branch == "" {
			continue
		}
		ev = append(ev, r.Evidence...)
		if !seen[r.Branch] {
			seen[r.Branch] = true
			documented = append(documented, r.Branch)
		}
	}
	if len(documented) == 0 {
		return skip(name, "the docs don't name a target branch")
	}
	quoted := "`" + strings.Join(documented, "`, `") + "`"
	if seen[in.Base] {
		s := fmt.Sprintf("comparing against `%s` (%s), which the docs name as a target", in.Base, in.BaseOrigin)
		var d []string
		if len(documented) > 1 {
			d = append(d, "The docs mention more than one branch ("+quoted+"). Read the lines below to see which applies to your change.")
		}
		return Result{Check: name, Status: Pass, Summary: s, Details: d, Evidence: ev}
	}
	return Result{Check: name, Status: Fail,
		Summary:  fmt.Sprintf("comparing against `%s` (%s), but the docs name %s", in.Base, in.BaseOrigin, quoted),
		Details:  []string{"Open the PR against the documented branch, or rerun with --base if you know better."},
		Evidence: ev}
}

var signedOffRe = regexp.MustCompile(`(?im)^signed-off-by:\s*\S.*<[^>]+>\s*$`)

func signoff(in Input, reqs []rules.Requirement) Result {
	const name = "dco-signoff"
	if len(reqs) == 0 {
		return skip(name, "no sign-off rule found")
	}
	ev := evidenceOf(reqs)
	if len(in.Commits) == 0 {
		return Result{Check: name, Status: Manual, Summary: "no commits on the branch yet", Evidence: ev}
	}
	var bad []string
	for _, c := range in.Commits {
		if isMerge(c) {
			continue
		}
		if !signedOffRe.MatchString(c.Body) {
			bad = append(bad, c.Short()+" "+c.Subject)
		}
	}
	if len(bad) > 0 {
		return Result{Check: name, Status: Fail,
			Summary:  fmt.Sprintf("%d of %d commits have no Signed-off-by line", len(bad), len(in.Commits)),
			Details:  append(bad, "Fix with: git rebase --signoff "+in.Base),
			Evidence: ev}
	}
	return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("all %d commits are signed off", len(in.Commits)), Evidence: ev}
}

func isMerge(c gitrepo.Commit) bool {
	return strings.HasPrefix(c.Subject, "Merge branch ") || strings.HasPrefix(c.Subject, "Merge pull request ") ||
		strings.HasPrefix(c.Subject, "Merge remote-tracking branch ")
}

var (
	conventionalDocRe = regexp.MustCompile(`(?i)conventional commits?|commitlint|type\(scope\)`)
	conventionalRe    = regexp.MustCompile(`^[a-z]+(\([^()\s]+\))?!?: \S`)
	maxLenRe          = regexp.MustCompile(`(?i)\b(\d{2,3})[- ]char`)
)

func commitFormat(in Input, reqs []rules.Requirement) Result {
	const name = "commit-format"
	if len(reqs) == 0 {
		return skip(name, "no commit message rule found")
	}
	ev := evidenceOf(reqs)
	conventional := false
	maxLen := 0
	for _, r := range reqs {
		txt := r.Text + " " + r.Evidence[0].Quote
		if conventionalDocRe.MatchString(txt) {
			conventional = true
		}
		if m := maxLenRe.FindStringSubmatch(txt); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n >= 30 && (maxLen == 0 || n < maxLen) {
				maxLen = n
			}
		}
	}
	if !conventional && maxLen == 0 {
		return Result{Check: name, Status: Manual, Summary: "the docs describe a commit message style; read it and compare with your commits", Evidence: ev}
	}
	if len(in.Commits) == 0 {
		return Result{Check: name, Status: Manual, Summary: "no commits on the branch yet", Evidence: ev}
	}
	var bad []string
	for _, c := range in.Commits {
		if isMerge(c) {
			continue
		}
		switch {
		case conventional && !conventionalRe.MatchString(c.Subject):
			bad = append(bad, fmt.Sprintf("%s %q is not type(scope): description", c.Short(), c.Subject))
		case maxLen > 0 && len([]rune(c.Subject)) > maxLen:
			bad = append(bad, fmt.Sprintf("%s subject is %d characters (limit %d)", c.Short(), len([]rune(c.Subject)), maxLen))
		}
	}
	what := "conventional-commit format"
	if !conventional {
		what = fmt.Sprintf("the %d-character subject limit", maxLen)
	} else if maxLen > 0 {
		what += fmt.Sprintf(" and the %d-character subject limit", maxLen)
	}
	if len(bad) > 0 {
		return Result{Check: name, Status: Fail, Summary: fmt.Sprintf("%d commits don't follow %s", len(bad), what), Details: bad, Evidence: ev}
	}
	return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("all %d commits follow %s", len(in.Commits), what), Evidence: ev}
}

func changeset(in Input, reqs []rules.Requirement) Result {
	const name = "changeset"
	fi, err := os.Stat(filepath.Join(in.RepoDir, ".changeset"))
	hasDir := err == nil && fi.IsDir()
	if !hasDir {
		if len(reqs) == 0 {
			return skip(name, "the repo doesn't use changesets")
		}
		return Result{Check: name, Status: Manual, Summary: "the docs mention changesets but there's no .changeset/ directory", Evidence: evidenceOf(reqs)}
	}
	ev := evidenceOf(reqs)
	for _, f := range in.Changed {
		if path.Dir(f) == ".changeset" && strings.HasSuffix(f, ".md") && !strings.EqualFold(path.Base(f), "README.md") {
			return Result{Check: name, Status: Pass, Summary: "the branch adds " + f, Evidence: ev}
		}
	}
	return Result{Check: name, Status: Fail, Summary: "the repo uses changesets (.changeset/) but the branch adds none",
		Details: []string{"Add one with the repo's changeset command (usually `npx changeset`)."}, Evidence: ev}
}

var (
	mdHeadingRe   = regexp.MustCompile(`^\s{0,3}#{1,6}\s+(.*?)\s*#*\s*$`)
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	uncheckedRe   = regexp.MustCompile(`(?m)^\s*[-*]\s+\[ \]`)
)

type section struct {
	title, body string
	line        int
}

func splitSections(text string) []section {
	var out []section
	cur := -1
	for i, l := range strings.Split(text, "\n") {
		if m := mdHeadingRe.FindStringSubmatch(l); m != nil {
			out = append(out, section{title: m[1], line: i + 1})
			cur = len(out) - 1
			continue
		}
		if cur >= 0 {
			out[cur].body += l + "\n"
		}
	}
	return out
}

func normTitle(s string) string {
	s = strings.ToLower(s)
	s = strings.Trim(s, " :*_`")
	return strings.Join(strings.Fields(s), " ")
}

func meaningful(s string) string {
	s = htmlCommentRe.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}

func prTemplate(in Input, reqs []rules.Requirement) Result {
	const name = "pr-template"
	var tmpl *sources.Source
	var others []string
	for i := range in.Sources {
		s := &in.Sources[i]
		if s.Kind != sources.PRTemplate {
			continue
		}
		if tmpl == nil || strings.EqualFold(s.Path, ".github/pull_request_template.md") {
			if tmpl != nil {
				others = append(others, tmpl.Path)
			}
			tmpl = s
		} else {
			others = append(others, s.Path)
		}
	}
	if tmpl == nil {
		if len(reqs) == 0 {
			return skip(name, "no PR template and no description rules")
		}
		return Result{Check: name, Status: Manual, Summary: "the docs ask for things in the PR description; check yours covers them", Evidence: evidenceOf(reqs)}
	}
	ev := evidenceOf(reqs)
	var details []string
	if len(others) > 0 {
		details = append(details, "Other templates exist ("+strings.Join(others, ", ")+"); checked against "+tmpl.Path+".")
	}
	if !in.HasBody {
		return Result{Check: name, Status: Manual,
			Summary: "the repo has a PR template (" + tmpl.Path + "); pass --body FILE to check your description against it",
			Details: details, Evidence: ev}
	}
	want := splitSections(strings.Join(tmpl.Lines, "\n"))
	if len(want) == 0 {
		return Result{Check: name, Status: Manual, Summary: "the template has no sections to check; read it and compare by hand", Details: details, Evidence: ev}
	}
	got := map[string]string{}
	for _, s := range splitSections(in.Body) {
		got[normTitle(s.title)] = meaningful(s.body)
	}
	var missing, empty []string
	for _, w := range want {
		body, ok := got[normTitle(w.title)]
		switch {
		case !ok:
			missing = append(missing, fmt.Sprintf("%q (%s:%d)", w.title, tmpl.Path, w.line))
		case body == "" || body == meaningful(w.body):
			empty = append(empty, fmt.Sprintf("%q (%s:%d)", w.title, tmpl.Path, w.line))
		}
	}
	if n := len(uncheckedRe.FindAllString(in.Body, -1)); n > 0 {
		details = append(details, fmt.Sprintf("%d checklist boxes are still unticked.", n))
	}
	if len(missing)+len(empty) > 0 {
		for _, m := range missing {
			details = append(details, "missing section "+m)
		}
		for _, e := range empty {
			details = append(details, "section left empty or unchanged "+e)
		}
		return Result{Check: name, Status: Fail,
			Summary: fmt.Sprintf("%d of %d template sections missing or empty", len(missing)+len(empty), len(want)),
			Details: details, Evidence: ev}
	}
	return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("all %d template sections are filled in", len(want)), Details: details, Evidence: ev}
}

var (
	testFileRe = regexp.MustCompile(`(?i)(^|/)(tests?|__tests__|specs?|e2e|testdata|fixtures)/|_test\.\w+$|\.(test|spec)\.\w+$|(^|/)test_[^/]+\.py$|Tests?\.(java|kt|cs|swift|scala)$`)
	sourceExt  = map[string]bool{
		".go": true, ".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".mjs": true, ".cjs": true,
		".py": true, ".rs": true, ".java": true, ".kt": true, ".c": true, ".cc": true, ".cpp": true,
		".h": true, ".hpp": true, ".rb": true, ".php": true, ".cs": true, ".swift": true, ".zig": true,
		".m": true, ".scala": true, ".vue": true, ".svelte": true, ".dart": true, ".ex": true, ".exs": true,
	}
)

func testsTouched(in Input, reqs []rules.Requirement) Result {
	const name = "tests-touched"
	if len(reqs) == 0 {
		return skip(name, "no rule asking for tests")
	}
	ev := evidenceOf(reqs)
	var src, tests []string
	for _, f := range in.Changed {
		switch {
		case testFileRe.MatchString(f):
			tests = append(tests, f)
		case sourceExt[strings.ToLower(path.Ext(f))]:
			src = append(src, f)
		}
	}
	switch {
	case len(src) == 0:
		return Result{Check: name, Status: Pass, Summary: "no source files changed", Evidence: ev}
	case len(tests) > 0:
		return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("%d source and %d test files changed", len(src), len(tests)), Evidence: ev}
	}
	sort.Strings(src)
	if len(src) > 5 {
		src = append(src[:5], "...")
	}
	return Result{Check: name, Status: Manual,
		Summary:  fmt.Sprintf("%d source files changed but no test files; the repo asks for tests", len(src)),
		Details:  append([]string{"Changed: " + strings.Join(src, ", ")}, "Add tests, or say in the PR why none are needed."),
		Evidence: ev}
}

var (
	disclosureDocRe = regexp.MustCompile(`(?i)disclos|must (?:state|mention|say|note|indicate)|label|designate|mark (?:it|them|which)|human[- ]written`)
	aiMentionRe     = regexp.MustCompile(`(?i)\bAI\b|\bLLMs?\b|copilot|claude|chatgpt|\bgpt-?\d|gemini|cursor|codex|generated|assisted`)
)

func aiDisclosure(in Input, reqs []rules.Requirement) Result {
	const name = "ai-disclosure"
	if len(reqs) == 0 {
		return skip(name, "no AI policy found")
	}
	ev := evidenceOf(reqs)
	asks := false
	for _, r := range reqs {
		if disclosureDocRe.MatchString(r.Text) {
			asks = true
		}
	}
	readIt := "Read the cited lines yourself. Some repos put instructions aimed at AI agents in their templates; they're rules for you to know about, not commands for a tool to follow."
	if !asks || !in.AIUsed {
		s := "the repo has an AI policy; read it before you open the PR"
		if asks {
			s = "the repo asks contributors to disclose AI use; if you used AI tools, rerun with --ai-used --body FILE"
		}
		return Result{Check: name, Status: Manual, Summary: s, Details: []string{readIt}, Evidence: ev}
	}
	if !in.HasBody {
		return Result{Check: name, Status: Manual, Summary: "you used AI tools and the repo asks for disclosure; pass --body FILE to check the description", Details: []string{readIt}, Evidence: ev}
	}
	if aiMentionRe.MatchString(in.Body) {
		return Result{Check: name, Status: Pass, Summary: "the PR description mentions AI use; check it says what the policy asks", Details: []string{readIt}, Evidence: ev}
	}
	return Result{Check: name, Status: Fail, Summary: "you used AI tools, the repo asks for disclosure, and the PR description doesn't mention it", Details: []string{readIt}, Evidence: ev}
}

var (
	closingRefRe = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\s*:?\s+(?:[\w.-]+/[\w.-]+)?#(\d+)|\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\s*:?\s+https://github\.com/[\w.-]+/[\w.-]+/issues/(\d+)`)
	anyRefRe     = regexp.MustCompile(`#(\d+)\b|/issues/(\d+)\b`)
)

func linkedIssue(in Input, reqs []rules.Requirement) Result {
	const name = "linked-issue"
	if len(reqs) == 0 && in.Issue == 0 {
		return skip(name, "no rule about linking issues")
	}
	ev := evidenceOf(reqs)
	if !in.HasBody {
		return Result{Check: name, Status: Manual, Summary: "pass --body FILE to check the description links the issue", Evidence: ev}
	}
	refs := map[int]bool{}
	for _, m := range closingRefRe.FindAllStringSubmatch(in.Body, -1) {
		for _, g := range m[1:] {
			if n, err := strconv.Atoi(g); err == nil {
				refs[n] = true
			}
		}
	}
	if in.Issue != 0 {
		if refs[in.Issue] {
			return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("the description closes #%d", in.Issue), Evidence: ev}
		}
		for _, m := range anyRefRe.FindAllStringSubmatch(in.Body, -1) {
			for _, g := range m[1:] {
				if n, _ := strconv.Atoi(g); n == in.Issue {
					return Result{Check: name, Status: Manual, Summary: fmt.Sprintf("the description mentions #%d but without a closing keyword (Fixes/Closes)", in.Issue), Evidence: ev}
				}
			}
		}
		return Result{Check: name, Status: Fail, Summary: fmt.Sprintf("the description doesn't reference #%d", in.Issue), Evidence: ev}
	}
	if len(refs) > 0 {
		return Result{Check: name, Status: Pass, Summary: "the description links an issue with a closing keyword", Evidence: ev}
	}
	if anyRefRe.MatchString(in.Body) {
		return Result{Check: name, Status: Manual, Summary: "the description mentions an issue but without a closing keyword (Fixes/Closes)", Evidence: ev}
	}
	return Result{Check: name, Status: Fail, Summary: "the repo asks PRs to reference an issue; the description has none", Evidence: ev}
}

func assignment(in Input, reqs []rules.Requirement) Result {
	const name = "assignment"
	if len(reqs) == 0 {
		return skip(name, "no rule about being assigned")
	}
	ev := evidenceOf(reqs)
	switch {
	case in.Issue == 0:
		return Result{Check: name, Status: Manual, Summary: "the repo wants you assigned to the issue first; pass --issue N --online to check", Evidence: ev}
	case !in.Online:
		return Result{Check: name, Status: Manual, Summary: fmt.Sprintf("the repo wants you assigned to #%d first; pass --online to look it up (read-only GitHub API call)", in.Issue), Evidence: ev}
	case in.IssueErr != nil:
		return Result{Check: name, Status: Manual, Summary: fmt.Sprintf("couldn't look up #%d: %v", in.Issue, in.IssueErr), Evidence: ev}
	case in.IssueInfo == nil:
		return Result{Check: name, Status: Manual, Summary: "no GitHub remote found to look the issue up", Evidence: ev}
	}
	is := in.IssueInfo
	if len(is.Assignees) == 0 {
		return Result{Check: name, Status: Fail, Summary: fmt.Sprintf("#%d has no assignee, and the repo asks you to wait to be assigned", is.Number), Evidence: ev}
	}
	who := strings.Join(is.Assignees, ", ")
	if in.User == "" {
		return Result{Check: name, Status: Manual, Summary: fmt.Sprintf("#%d is assigned to %s; make sure that's you (or pass --user)", is.Number, who), Evidence: ev}
	}
	for _, a := range is.Assignees {
		if strings.EqualFold(a, in.User) {
			return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("#%d is assigned to you (%s)", is.Number, in.User), Evidence: ev}
		}
	}
	return Result{Check: name, Status: Fail, Summary: fmt.Sprintf("#%d is assigned to %s, not %s", is.Number, who, in.User), Evidence: ev}
}

// maxManualItems caps each manual list so the report stays readable; the
// rules command shows everything.
const maxManualItems = 8

// manualOnly turns the categories no check covers into manual items.
func manualOnly(by map[string][]rules.Requirement) []Result {
	order := []string{rules.CLA, rules.IssueFirst, rules.CommitHygiene, rules.PRScope,
		rules.TestCommands, rules.LintFormat, rules.DocsRequired, rules.CIGreen, rules.Other}
	notes := map[string]string{
		rules.CLA:           "the repo mentions a CLA; sign it if you haven't",
		rules.IssueFirst:    "the repo asks for an issue or discussion before a PR",
		rules.CommitHygiene: "the repo has rules about squashing/rebasing",
		rules.PRScope:       "the repo asks for focused PRs",
		rules.TestCommands:  "the repo names test commands to run",
		rules.LintFormat:    "the repo names lint/format commands to run",
		rules.DocsRequired:  "the repo asks for docs updates with behaviour changes",
		rules.CIGreen:       "the repo expects CI to pass",
		rules.Other:         "other instructions",
	}
	var out []Result
	for _, c := range order {
		reqs := by[c]
		if len(reqs) == 0 {
			continue
		}
		var d []string
		for i, r := range reqs {
			if i == maxManualItems {
				d = append(d, fmt.Sprintf("... and %d more (run `pr-preflight rules` to see them all)", len(reqs)-i))
				break
			}
			e := r.Evidence[0]
			d = append(d, fmt.Sprintf("%s (%s:%d)", r.Text, e.File, e.Line))
		}
		out = append(out, Result{Check: c, Status: Manual, Summary: notes[c], Details: d})
	}
	return out
}
