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

	"github.com/kundan121/pr-preflight/internal/ci"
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
	BaseRef    string // ref actually used, e.g. upstream/main
	BaseOrigin string // "--base", "documented target" or "default branch"
	Slug       string // owner/repo of the GitHub remote, if any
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

	CI          *ci.Plan        // nil if not planned
	CIRan       bool            // --run was given
	CIResults   []ci.JobOutcome // with --run
	TestingFile string          // where the Testing draft was written
	CICommit    string          // commit the run used
	CIDirty     bool            // the working tree had changes the run left out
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
		ciCommands(in),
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
	var d []string
	if len(documented) > 1 {
		d = append(d, "The docs mention more than one branch ("+quoted+"). Read the lines below to see which applies to your change.")
	}
	if in.BaseOrigin != "--base" {
		// The base was picked from the docs, so comparing it with the docs
		// proves nothing. Say what was assumed instead.
		return Result{Check: name, Status: Manual,
			Summary: fmt.Sprintf("assumed `%s` from the docs; pass --base if you're targeting something else", in.Base),
			Details: d, Evidence: ev}
	}
	if seen[in.Base] {
		s := fmt.Sprintf("comparing against `%s` (%s), which the docs name as a target", in.Base, in.BaseOrigin)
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
		ref := in.BaseRef
		if ref == "" {
			ref = in.Base
		}
		return Result{Check: name, Status: Fail,
			Summary:  fmt.Sprintf("%d of %s %s no Signed-off-by line", len(bad), plural(len(in.Commits), "commit"), verb(len(bad), "has", "have")),
			Details:  append(bad, "Fix with: git rebase --signoff "+ref),
			Evidence: ev}
	}
	return Result{Check: name, Status: Pass, Summary: allOf(len(in.Commits), "commit") + " " + verb(len(in.Commits), "is", "are") + " signed off", Evidence: ev}
}

func isMerge(c gitrepo.Commit) bool {
	return c.Parents > 1 || strings.HasPrefix(c.Subject, "Merge branch ") || strings.HasPrefix(c.Subject, "Merge pull request ") ||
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
		who := plural(len(bad), "commit") + " " + verb(len(bad), "doesn't", "don't")
		return Result{Check: name, Status: Fail, Summary: who + " follow " + what, Details: bad, Evidence: ev}
	}
	return Result{Check: name, Status: Pass, Summary: allOf(len(in.Commits), "commit") + " " + verb(len(in.Commits), "follows", "follow") + " " + what, Evidence: ev}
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
	code := false
	for _, f := range in.Changed {
		if sourceExt[strings.ToLower(path.Ext(f))] {
			code = true
			break
		}
	}
	if !code {
		// Docs- or CI-only changes often don't need one.
		return Result{Check: name, Status: Manual, Summary: "the repo uses changesets but the branch changes no source files; add one if the change is user-facing",
			Evidence: ev}
	}
	return Result{Check: name, Status: Fail, Summary: "the repo uses changesets (.changeset/) but the branch adds none",
		Details: []string{"Add one with the repo's changeset command (usually `npx changeset`)."}, Evidence: ev}
}

var (
	mdHeadingRe   = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)
	fenceRe       = regexp.MustCompile("^\\s{0,3}(```|~~~)")
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	uncheckedRe   = regexp.MustCompile(`(?m)^\s*[-*]\s+\[ \]`)
	checkboxRe    = regexp.MustCompile(`^\s*[-*]\s+\[[ xX]\]`)
	// A section the template says can be left out. "(optional)" and "if
	// applicable" only count in the heading: in the body they usually apply
	// to items inside a required section ("add one of these kinds, if
	// applicable"). In the body it takes "Remove this section if ..." or
	// "If this PR does not ..., delete this entire section".
	optionalTitleRe = regexp.MustCompile(`(?i)\boptional\b|\bif applicable\b`)
	optionalBodyRe  = regexp.MustCompile(`(?i)\b(?:delete|remove)\b[^.\n]{0,40}\bif\b|\bif\b[^.\n]{0,80}\b(?:delete|remove)\b[^.\n]{0,30}\bsection\b`)
)

type section struct {
	title, body string
	line, level int
}

// splitSections cuts markdown into sections at ATX headings. Lines inside
// fenced code blocks are never headings (a "# comment" in a shell snippet).
func splitSections(text string) []section {
	var out []section
	cur := -1
	fence := ""
	for i, l := range strings.Split(text, "\n") {
		if m := fenceRe.FindStringSubmatch(l); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case fence == m[1]:
				fence = ""
			}
		} else if fence == "" {
			if m := mdHeadingRe.FindStringSubmatch(l); m != nil {
				out = append(out, section{title: m[2], line: i + 1, level: len(m[1])})
				cur = len(out) - 1
				continue
			}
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
	var missing, empty, boxes, optional []string
	checked, optionalFilled := 0, 0
	for i, w := range want {
		wantBody := meaningful(w.body)
		if wantBody == "" && i+1 < len(want) && want[i+1].level > w.level {
			// A parent heading like "## Checklist" over "### Tests": its
			// subsections are checked, it has nothing of its own.
			continue
		}
		loc := fmt.Sprintf("%q (%s:%d)", w.title, tmpl.Path, w.line)
		body, ok := got[normTitle(w.title)]
		// An optional section may be deleted or left empty; never a failure,
		// and never counted as a required section, filled in or not.
		if optionalTitleRe.MatchString(w.title) || optionalBodyRe.MatchString(w.body) {
			if !ok || body == "" || body == wantBody {
				optional = append(optional, loc)
			} else {
				optionalFilled++
			}
			continue
		}
		checked++
		switch {
		case !ok:
			missing = append(missing, loc)
		case body == "":
			empty = append(empty, loc)
		case body == wantBody && checkboxOnly(w.body):
			// Unticked boxes may be fine (not every item applies), so
			// this is for the author to look at, not a failure.
			boxes = append(boxes, loc)
		case body == wantBody:
			empty = append(empty, loc)
		}
	}
	if n := len(uncheckedRe.FindAllString(htmlCommentRe.ReplaceAllString(in.Body, ""), -1)); n > 0 {
		boxWord := "checklist boxes are"
		if n == 1 {
			boxWord = "checklist box is"
		}
		details = append(details, fmt.Sprintf("%d %s still unticked.", n, boxWord))
	}
	for _, m := range missing {
		details = append(details, "missing section "+m)
	}
	for _, e := range empty {
		details = append(details, "section left empty or unchanged "+e)
	}
	for _, b := range boxes {
		details = append(details, "checklist left as in the template "+b)
	}
	for _, o := range optional {
		details = append(details, "optional, left out: "+o)
	}
	switch {
	case len(missing)+len(empty) > 0:
		return Result{Check: name, Status: Fail,
			Summary: fmt.Sprintf("%d of %s missing or empty", len(missing)+len(empty), requiredSections(checked)),
			Details: details, Evidence: ev}
	case len(boxes) > 0:
		what := "are untouched checklists"
		if len(boxes) == 1 {
			what = "is an untouched checklist"
		}
		return Result{Check: name, Status: Manual,
			Summary: fmt.Sprintf("%d of %s %s; tick what applies", len(boxes), requiredSections(checked), what),
			Details: details, Evidence: ev}
	}
	var summary string
	switch checked {
	case 0:
		summary = "no required template sections"
	case 1:
		summary = "the 1 required template section is filled in"
	default:
		summary = "all " + requiredSections(checked) + " are filled in"
	}
	if optionalFilled > 0 {
		summary += fmt.Sprintf("; %d optional filled in", optionalFilled)
	}
	if len(optional) > 0 {
		summary += fmt.Sprintf("; %d optional left out", len(optional))
	}
	return Result{Check: name, Status: Pass, Summary: summary, Details: details, Evidence: ev}
}

// plural formats a count with a noun: "1 source file", "3 source files".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// requiredSections is "1 required template section" or "N required
// template sections".
func requiredSections(n int) string { return plural(n, "required template section") }

// verb picks the singular or plural form for a count: verb(1, "is", "are").
func verb(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// allOf is "the 1 commit" or "all 3 commits".
func allOf(n int, noun string) string {
	if n == 1 {
		return "the 1 " + noun
	}
	return "all " + plural(n, noun)
}

// checkboxOnly reports whether a section is nothing but "- [ ]" items.
func checkboxOnly(body string) bool {
	n := 0
	for _, l := range strings.Split(htmlCommentRe.ReplaceAllString(body, ""), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if !checkboxRe.MatchString(l) {
			return false
		}
		n++
	}
	return n > 0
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
		return Result{Check: name, Status: Pass, Summary: plural(len(src), "source file") + " and " + plural(len(tests), "test file") + " changed", Evidence: ev}
	}
	n := len(src)
	sort.Strings(src)
	if len(src) > 5 {
		src = append(src[:5], "...")
	}
	return Result{Check: name, Status: Manual,
		Summary:  plural(n, "source file") + " changed but no test files; the repo asks for tests",
		Details:  append([]string{"Changed: " + strings.Join(src, ", ")}, "Add tests, or say in the PR why none are needed."),
		Evidence: ev}
}

var (
	disclosureDocRe = regexp.MustCompile(`(?i)disclos|must (?:state|mention|say|note|indicate)|label|designate|mark (?:it|them|which)|human[- ]written`)
	// Only words that mean AI on their own. "cursor", "generated" and
	// "assisted" turn up in ordinary PR text, so they need "AI" next to them
	// (which \bAI\b already catches) or a tool-like word after them.
	aiMentionRe = regexp.MustCompile(`(?i)\bAI\b|\bLLMs?\b|copilot|\bclaude\b|chatgpt|\bgpt-?\d|\bgemini\b|\bcodex\b|\bcursor (?:ai|ide|editor|agent)\b`)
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
	// Template comments like "<!-- say if you used AI -->" don't count.
	if aiMentionRe.MatchString(meaningful(in.Body)) {
		return Result{Check: name, Status: Pass, Summary: "the PR description mentions AI use; check it says what the policy asks", Details: []string{readIt}, Evidence: ev}
	}
	return Result{Check: name, Status: Fail, Summary: "you used AI tools, the repo asks for disclosure, and the PR description doesn't mention it", Details: []string{readIt}, Evidence: ev}
}

var (
	// Groups: 1 owner/repo, 2 number, 3 owner/repo (URL form), 4 number.
	closingRefRe = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\s*:?\s+([\w.-]+/[\w.-]+)?#(\d+)|\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\s*:?\s+https://github\.com/([\w.-]+/[\w.-]+)/issues/(\d+)`)
	anyRefRe     = regexp.MustCompile(`([\w.-]+/[\w.-]+)?#(\d+)\b|github\.com/([\w.-]+/[\w.-]+)/issues/(\d+)\b`)
)

// issueRefs returns the issue numbers re finds in body. With own set, refs
// qualified with another owner/repo are left out.
func issueRefs(re *regexp.Regexp, body, own string, ownOnly bool) map[int]bool {
	refs := map[int]bool{}
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		for i := 1; i+1 < len(m); i += 2 {
			if m[i+1] == "" {
				continue
			}
			if ownOnly && m[i] != "" && !strings.EqualFold(m[i], own) {
				continue
			}
			if n, err := strconv.Atoi(m[i+1]); err == nil {
				refs[n] = true
			}
		}
	}
	return refs
}

// issueProblem says what's wrong with the looked-up issue, if anything.
func issueProblem(in Input) string {
	if in.IssueInfo == nil {
		return ""
	}
	switch {
	case in.IssueInfo.IsPR:
		return fmt.Sprintf("#%d is a pull request, not an issue", in.IssueInfo.Number)
	case strings.EqualFold(in.IssueInfo.State, "closed"):
		return fmt.Sprintf("#%d is closed", in.IssueInfo.Number)
	}
	return ""
}

func linkedIssue(in Input, reqs []rules.Requirement) Result {
	const name = "linked-issue"
	if len(reqs) == 0 && in.Issue == 0 {
		return skip(name, "no rule about linking issues")
	}
	ev := evidenceOf(reqs)
	if !in.HasBody {
		return Result{Check: name, Status: Manual, Summary: "pass --body FILE to check the description links the issue", Evidence: ev}
	}
	body := htmlCommentRe.ReplaceAllString(in.Body, "")
	if in.Issue != 0 {
		if p := issueProblem(in); p != "" {
			return Result{Check: name, Status: Fail, Summary: p, Evidence: ev}
		}
		if issueRefs(closingRefRe, body, in.Slug, true)[in.Issue] {
			return Result{Check: name, Status: Pass, Summary: fmt.Sprintf("the description closes #%d", in.Issue), Evidence: ev}
		}
		// Without a known slug, a qualified mention might be this repo.
		if issueRefs(anyRefRe, body, in.Slug, in.Slug != "")[in.Issue] {
			return Result{Check: name, Status: Manual, Summary: fmt.Sprintf("the description mentions #%d but without a closing keyword (Fixes/Closes)", in.Issue), Evidence: ev}
		}
		return Result{Check: name, Status: Fail, Summary: fmt.Sprintf("the description doesn't reference #%d", in.Issue), Evidence: ev}
	}
	if len(issueRefs(closingRefRe, body, "", false)) > 0 {
		return Result{Check: name, Status: Pass, Summary: "the description links an issue with a closing keyword", Evidence: ev}
	}
	if anyRefRe.MatchString(body) {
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
	if p := issueProblem(in); p != "" {
		return Result{Check: name, Status: Fail, Summary: p, Evidence: ev}
	}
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
