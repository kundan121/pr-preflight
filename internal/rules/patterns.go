package rules

import "regexp"

// Category names match docs/ground-truth.md.
const (
	TargetBranch  = "target-branch"
	DCOSignoff    = "dco-signoff"
	CLA           = "cla"
	Changeset     = "changeset"
	CommitFormat  = "commit-format"
	CommitHygiene = "commit-hygiene"
	IssueFirst    = "issue-first"
	Assignment    = "assignment"
	LinkedIssue   = "linked-issue"
	AIDisclosure  = "ai-disclosure"
	PRTemplate    = "pr-template"
	PRScope       = "pr-scope"
	TestsRequired = "tests-required"
	DocsRequired  = "docs-required"
	LintFormat    = "lint-format"
	TestCommands  = "test-commands"
	CIGreen       = "ci-green"
	Other         = "other"
)

// matcher tags a line with a category when re matches it.
type matcher struct {
	category string
	re       *regexp.Regexp
}

func re(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)` + s) }

// branchNames are the branch names we recognise in prose.
const branchNames = "main|master|develop|development|dev|trunk|canary|next|stable"

// matchers are deliberately plain keyword patterns. Each one should be
// explainable by pointing at the words it looks for.
var matchers = []matcher{
	{TargetBranch, re("(?:against|target(?:s|ing)?|onto|on top of|based on|branch(?:ed)? (?:off|from)|(?:create|make) your branch from|submit(?:ted)? to|merged? into|open(?:ed)? (?:pull requests? |prs? )?(?:to|on)) (?:the )?[`'\"]?(?:" + branchNames + `)\b|--base[ =]\S+`)},
	{DCOSignoff, re(`signed-off-by|sign(?:ed)?[- ]?off|\bDCO\b|developer certificate of origin|git commit (?:-\w*s\b|--signoff)`)},
	{CLA, re(`\bCLA\b|contributor licen[cs]e agreement|individual contributor licen`)},
	{Changeset, re(`changesets?\b|\.changeset/`)},
	{CommitFormat, re(`commit messages?|conventional commits?|commit (?:title|subject|summary)|imperative mood|commitlint|(?:pr|pull request) title|\b(?:50|72) char|type\(scope\)`)},
	{CommitHygiene, re(`squash|rebas(?:e|ed|ing)\b|merge commits?|logical (?:units|commits)|single commit|fixup|force[- ]push`)},
	{IssueFirst, re(`(?:open|create|file|start) (?:an? |a new )?(?:\w+ )?(?:issue|discussion)s? (?:first|before)|(?:before|prior to) (?:you )?(?:start|begin|open|submit|work)\w*.{0,60}(?:issue|discuss)|discuss\w*.{0,40}(?:before|first)|(?:accepted|approved|triaged) issue|enhancement issue|announce your intentions|wip (?:pr|pull request)s?|proposal first`)},
	{Assignment, re(`assign(?:ed|ment)?\b.{0,30}(?:to you|before|first|issue)|wait(?:ing)? (?:to be|until) assigned|be assigned|get assigned`)},
	{LinkedIssue, re(`(?:closes|fixes|resolves|close|fix|resolve) #|issue (?:reference|number|url|link)|link(?:ed)? (?:to )?(?:the |an |a )?(?:related )?issue|reference (?:the |an |any )?(?:related )?issues?|mention it at the top|closing keyword`)},
	{AIDisclosure, re(`\bAI\b|\bA\.I\.|\bLLMs?\b|copilot|chatgpt|\bclaude\b|cursor|generative|(?:ai|agent|machine|auto)[- ]generated|human[- ]written|human[- ]in[- ]the[- ]loop|one-shot by an agent|coding (?:agent|assistant)`)},
	{PRTemplate, re(`template|(?:pr|pull request) descriptions?|description (?:of|should|must)|fill (?:in|out)|motivation|release[- ]note|mandatory|summary|leave (?:this|it) empty|explanation of testing|justification`)},
	{PRScope, re(`\bsmall(?:er)? (?:pr|pull request|change)s?|focused|one (?:change|scope|thing|feature|fix) per|one pr, one|single (?:purpose|concern|logical change)|massive pr|clearly scoped|unrelated changes|keep (?:prs?|pull requests?|changes) (?:small|short|focused)`)},
	{TestsRequired, re(`(?:add|write|include|submit|update)s? (?:\w+ )?(?:unit |new |regression |integration )?tests?\b|tests? for (?:your|the|any|new) |should be tested|test coverage|covered by (?:a )?tests?|tests? (?:that|which) (?:would )?fail`)},
	{DocsRequired, re(`(?:update|include|add|write)s? (?:the )?(?:\w+ )?(?:doc(?:s|umentation)?|readme)\b|documentation (?:when|for|if)|update it in the same pr`)},
	{LintFormat, re(`\blint(?:s|er|ing)?\b|linc\b|gofmt|gofumpt|golint|prettier|eslint|clippy|rustfmt|cargo fmt|zig fmt|swiftlint|\bblack\b|\bruff\b|type[- ]?check|\bflow\b|format (?:your|the|all) code|formatted with|code style check`)},
	{TestCommands, re(`(?:yarn|npm|pnpm|bun|go|cargo|make|zig build|pytest|tox|nox|gradlew?|mvn|bazel|x\.py)(?: run)? [\w:./-]*test|test suite|tests? pass|run (?:the )?(?:full |unit |whole )?tests?|check:types|npm run build|translations:check|\w+Test\b`)},
	{CIGreen, re(`\bci\b.{0,30}(?:pass|green|succeed)|(?:checks|workflows|builds?) (?:must |should )?(?:pass|be green)|status checks`)},
}

// normative marks a line as telling the reader to do something.
var normative = re(`\b(?:must|should|shall|please|required?|requires|make sure|ensure|don't|do not|never|always|need(?:s)? to|have to|has to|be sure|mandatory|expected to|only accept|will (?:be|likely be) closed|may be closed|closed automatically|not (?:be )?(?:accepted|merged)|before (?:you )?(?:submit|open|creat|push|send|start|mak)\w*|you (?:will )?need|remember to|it is preferr?able|avoid|(?:most |more )?likely to be (?:accepted|merged)|not looking for)\b`)

// imperative marks a line that starts with an instruction verb, as checklist
// and bullet items often do ("Run `yarn test`", "Add tests").
var imperative = re(`^(?:add|run|use|write|update|include|create|open|fork|sign|squash|rebase|format|follow|explain|describe|link|reference|test|ensure|make|keep|read|attach|complete|document|check|verify|wait|comment|discuss|submit|install|commit|push|regenerate|delete|remove|avoid|mention)\b`)

// relevantHeading marks sections whose list items are rules even without a
// normative word.
var relevantHeading = re(`pull request|\bprs?\b|before (?:you )?submit|submitting|commit|contribut|checklist|guideline|review|testing|\bai\b|policy|requirement|patch|merge|sign|cla|dco|workflow|process|convention`)

// branchRe pulls the branch name out of a target-branch line.
// The text right after the branch word is captured so branchOf can reject
// mentions that aren't branches ("the main repository", "next@canary").
var branchRe = re("(?:against|target(?:s|ing)?|onto|on top of|based on|branch(?:ed)? (?:off|from)|(?:create|make) your branch from|submit(?:ted)? to|merged? into|open(?:ed)? (?:pull requests? |prs? )?(?:to|on)) (?:the )?([`'\"]?)(" + branchNames + `)\b(.{0,24})|--base[ =]['"]?([\w./-]+)`)

// notBranch rejects a branch word followed by something that shows it is
// a repo, server, release or package name rather than a branch.
var notBranch = re("^[`'\"]?(?:[@/-]\\w|\\s+(?:[`'\"]|repo\\b|repos\\b|repository|server|release|version|build|channel|site|website|project|package|tag|instance|docs|documentation|codebase|api|environment|image|app))")
