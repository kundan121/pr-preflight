// Package rules turns collected sources into requirements, each with the file
// and line it came from. Extraction is plain pattern matching: no guessing and
// no model. A requirement says "the repo wrote this down here"; deciding what
// it means is left to the person (or agent) reading the report.
package rules

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/kundan121/pr-preflight/internal/sources"
)

// Evidence is a file and line a requirement was found on.
type Evidence struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Quote string `json:"quote"`
}

// Requirement is one rule found in the repo.
type Requirement struct {
	ID       string     `json:"id"`
	Category string     `json:"category"`
	Text     string     `json:"text"`
	Check    string     `json:"check"` // "auto" if phase 2 can check it on a branch, else "manual"
	Branch   string     `json:"branch,omitempty"`
	Note     string     `json:"note,omitempty"`
	Evidence []Evidence `json:"evidence"`
}

// Options tune extraction.
type Options struct {
	// DefaultBranch is the repo's default branch, if known. A documented
	// target branch that differs from it gets a note.
	DefaultBranch string
}

// autoCategories are the ones `pr-preflight check` can test against a branch.
var autoCategories = map[string]bool{
	DCOSignoff: true, CommitFormat: true, Changeset: true, TargetBranch: true,
	PRTemplate: true, TestsRequired: true, AIDisclosure: true, LinkedIssue: true,
}

// strongCategories are specific enough to report from any prose line, even
// one without "must"/"should"/"please".
var strongCategories = map[string]bool{
	DCOSignoff: true, CLA: true, Changeset: true, TargetBranch: true,
	IssueFirst: true, Assignment: true, LinkedIssue: true,
}

const maxText = 200

// Extract finds requirements in the given sources.
func Extract(srcs []sources.Source, opt Options) []Requirement {
	var reqs []Requirement
	for _, s := range srcs {
		switch {
		case s.Kind.Prose():
			reqs = append(reqs, fromProse(s)...)
		default:
			reqs = append(reqs, fromConfig(s)...)
		}
	}
	reqs = mergeAdjacent(reqs)
	sort.SliceStable(reqs, func(i, j int) bool {
		a, b := reqs[i].Evidence[0], reqs[j].Evidence[0]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return reqs[i].Category < reqs[j].Category
	})
	counts := map[string]int{}
	for i := range reqs {
		r := &reqs[i]
		counts[r.Category]++
		r.ID = fmt.Sprintf("%s-%d", r.Category, counts[r.Category])
		if autoCategories[r.Category] {
			r.Check = "auto"
		} else {
			r.Check = "manual"
		}
		if r.Category == TargetBranch && r.Branch != "" && opt.DefaultBranch != "" && r.Branch != opt.DefaultBranch {
			r.Note = fmt.Sprintf("documented target %q differs from the default branch %q", r.Branch, opt.DefaultBranch)
		}
	}
	return reqs
}

var (
	headingRe  = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)
	fenceRe    = regexp.MustCompile("^\\s*(```|~~~)")
	listRe     = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+`)
	checkboxRe = regexp.MustCompile(`^\[[ xX]\]\s*`)
	htmlTagRe  = regexp.MustCompile(`<!--|-->|</?(?:details|summary|br|p|b|i|em|strong|sub|sup)\s*/?>`)
	linkRe     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

// clean strips markdown decoration so patterns see the words.
func clean(line string) (text string, isList bool) {
	t := strings.TrimSpace(line)
	for strings.HasPrefix(t, ">") {
		t = strings.TrimSpace(strings.TrimPrefix(t, ">"))
	}
	t = htmlTagRe.ReplaceAllString(t, " ")
	t = strings.TrimSpace(t)
	if loc := listRe.FindStringIndex(t); loc != nil {
		isList = true
		t = t[loc[1]:]
	}
	t = checkboxRe.ReplaceAllString(t, "")
	t = linkRe.ReplaceAllString(t, "$1")
	t = strings.NewReplacer("**", "", "__", "").Replace(t)
	t = spaceRe.ReplaceAllString(strings.TrimSpace(t), " ")
	return t, isList
}

func fromProse(s sources.Source) []Requirement {
	var out []Requirement
	inFence := false
	heading := ""
	// leadIn is set by a normative line ending in ":" ("Any PR should
	// involve:") and carries over the list that follows it.
	leadIn := false
	isTemplate := s.Kind == sources.PRTemplate
	for i, raw := range s.Lines {
		if fenceRe.MatchString(raw) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := headingRe.FindStringSubmatch(raw); m != nil {
			heading, _ = clean(m[2])
			leadIn = false
			if isTemplate && heading != "" {
				// A section heading in a PR template is a section to fill in.
				out = append(out, newReq(PRTemplate, s.Path, i+1, raw, "Fill in the PR template section: "+heading))
			}
			continue
		}
		text, isList := clean(raw)
		if len(text) < 4 {
			continue
		}
		cats := categories(text)
		norm := normative.MatchString(text) || imperative.MatchString(text)
		inRules := isTemplate || relevantHeading.MatchString(heading)
		candidate := norm || (isList && (inRules || leadIn)) || isTemplate
		listRule := isList && leadIn
		if !isList {
			leadIn = norm && strings.HasSuffix(text, ":")
		}

		emitted := false
		for _, c := range cats {
			if candidate || strongCategories[c] {
				r := newReq(c, s.Path, i+1, raw, text)
				if c == TargetBranch {
					r.Branch = branchOf(text)
				}
				out = append(out, r)
				emitted = true
			}
		}
		if !emitted && len(cats) == 0 && (listRule || (norm && inRules)) {
			out = append(out, newReq(Other, s.Path, i+1, raw, text))
		}
	}
	return out
}

func categories(text string) []string {
	var cats []string
	for _, m := range matchers {
		if !m.re.MatchString(text) {
			continue
		}
		// A target-branch hit needs a mention that really names a branch.
		if m.category == TargetBranch && branchOf(text) == "" {
			continue
		}
		cats = append(cats, m.category)
	}
	return cats
}

// branchOf returns the first branch name the line points PRs at, or "".
func branchOf(text string) string {
	for _, m := range branchRe.FindAllStringSubmatch(text, -1) {
		// m[1] opening quote, m[2] branch word, m[3] what follows, m[4] --base value.
		if m[2] != "" {
			if notBranch.MatchString(m[3]) {
				continue
			}
			// A quoted name must close right away: `develop`, not `next dev`.
			if m[1] != "" && !strings.HasPrefix(m[3], m[1]) {
				continue
			}
			return strings.ToLower(m[2])
		}
		if m[4] != "" {
			b := strings.TrimRight(m[4], ".,;:)`'\"")
			for _, remote := range []string{"origin/", "upstream/"} {
				b = strings.TrimPrefix(b, remote)
			}
			if b != "" {
				return b
			}
		}
	}
	return ""
}

// fromConfig turns tool configs into requirements: the config's presence is
// itself the evidence (its first non-empty line is cited).
func fromConfig(s sources.Source) []Requirement {
	first := func() (int, string) {
		for i, l := range s.Lines {
			if strings.TrimSpace(l) != "" {
				return i + 1, l
			}
		}
		return 0, ""
	}
	var cat, text string
	switch s.Kind {
	case sources.Changeset:
		cat, text = Changeset, "The repo uses changesets ("+s.Path+"); PRs usually need a changeset file."
	case sources.DCO:
		cat, text = DCOSignoff, "A DCO bot is configured ("+s.Path+"); commits need Signed-off-by."
	case sources.CLA:
		cat, text = CLA, "A CLA bot is configured ("+s.Path+"); you may need to sign a CLA."
	case sources.Commitlint:
		cat, text = CommitFormat, "commitlint is configured ("+s.Path+"); commit messages are checked against it."
	case sources.GitHooks:
		for i, l := range s.Lines {
			if strings.Contains(strings.ToLower(l), "commitlint") {
				return []Requirement{newReq(CommitFormat, s.Path, i+1, l, "A git hook runs commitlint ("+s.Path+").")}
			}
		}
		return nil
	default:
		return nil
	}
	n, l := first()
	if n == 0 {
		return nil
	}
	return []Requirement{newReq(cat, s.Path, n, l, text)}
}

func newReq(cat, file string, line int, raw, text string) Requirement {
	if len(text) > maxText {
		text = strings.TrimSpace(truncate(text, maxText)) + "..."
	}
	q := truncate(strings.TrimSpace(raw), maxText)
	return Requirement{Category: cat, Text: text, Evidence: []Evidence{{File: file, Line: line, Quote: q}}}
}

// truncate cuts s to at most n bytes without splitting a UTF-8 character.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// mergeAdjacent folds a requirement into the previous one of the same
// category when it sits on the next line of the same file (a sentence that
// wraps, or a run of related bullets).
func mergeAdjacent(in []Requirement) []Requirement {
	var out []Requirement
	last := map[string]int{} // category+file -> index in out
	for _, r := range in {
		ev := r.Evidence[0]
		key := r.Category + "\x00" + ev.File
		if j, ok := last[key]; ok {
			prev := &out[j]
			pl := prev.Evidence[len(prev.Evidence)-1].Line
			if ev.Line == pl+1 && r.Category != PRTemplate {
				prev.Evidence = append(prev.Evidence, ev)
				if prev.Branch == "" {
					prev.Branch = r.Branch
				}
				continue
			}
		}
		last[key] = len(out)
		out = append(out, r)
	}
	return out
}
