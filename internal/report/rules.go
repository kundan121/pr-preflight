// Package report formats pr-preflight output as text/markdown or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/kundan121/pr-preflight/internal/rules"
)

// categoryOrder is the order sections are printed in: things that block a PR
// outright first, softer guidance last.
var categoryOrder = []string{
	rules.TargetBranch, rules.DCOSignoff, rules.CLA, rules.AIDisclosure,
	rules.IssueFirst, rules.Assignment, rules.LinkedIssue, rules.Changeset,
	rules.CommitFormat, rules.CommitHygiene, rules.PRTemplate, rules.PRScope,
	rules.TestsRequired, rules.TestCommands, rules.LintFormat, rules.DocsRequired,
	rules.CIGreen, rules.Other,
}

// RulesMeta describes the run, for the report header.
type RulesMeta struct {
	Path          string   `json:"path"`
	DefaultBranch string   `json:"default_branch,omitempty"`
	Sources       []string `json:"sources"`
}

// RulesMarkdown writes requirements grouped by category, each with its
// evidence locations.
func RulesMarkdown(w io.Writer, meta RulesMeta, reqs []rules.Requirement) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Contributing rules found in %s\n\n", meta.Path)
	fmt.Fprintf(&b, "%s from %s.", plural(len(reqs), "requirement"), plural(len(meta.Sources), "file"))
	if meta.DefaultBranch != "" {
		fmt.Fprintf(&b, " Default branch: `%s`.", meta.DefaultBranch)
	}
	b.WriteString(" Each one points at the line it came from; read the line before acting on it.\n")
	if len(reqs) == 0 {
		b.WriteString("\nNo rules found. The repo may keep them somewhere this tool doesn't read (a website or wiki).\n")
	}
	byCat := map[string][]rules.Requirement{}
	for _, r := range reqs {
		byCat[r.Category] = append(byCat[r.Category], r)
	}
	for _, c := range categoryOrder {
		rs := byCat[c]
		if len(rs) == 0 {
			continue
		}
		check := "manual"
		if rs[0].Check == "auto" {
			check = "auto-checkable"
		}
		fmt.Fprintf(&b, "\n## %s (%s)\n\n", c, check)
		for _, r := range rs {
			fmt.Fprintf(&b, "- %s\n", r.Text)
			locs := make([]string, len(r.Evidence))
			for i, e := range r.Evidence {
				locs[i] = fmt.Sprintf("%s:%d", e.File, e.Line)
			}
			fmt.Fprintf(&b, "  `%s` %s\n", r.ID, compactLocs(locs))
			if r.Note != "" {
				fmt.Fprintf(&b, "  **Note:** %s\n", r.Note)
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// compactLocs joins locations, collapsing consecutive lines of one file
// (a.md:3, a.md:4, a.md:5 -> a.md:3-5).
func compactLocs(locs []string) string {
	type run struct {
		file       string
		start, end int
	}
	var runs []run
	for _, l := range locs {
		i := strings.LastIndex(l, ":")
		n, _ := strconv.Atoi(l[i+1:])
		f := l[:i]
		if k := len(runs) - 1; k >= 0 && runs[k].file == f && runs[k].end+1 == n {
			runs[k].end = n
			continue
		}
		runs = append(runs, run{f, n, n})
	}
	out := make([]string, len(runs))
	for i, r := range runs {
		if r.start == r.end {
			out[i] = fmt.Sprintf("%s:%d", r.file, r.start)
		} else {
			out[i] = fmt.Sprintf("%s:%d-%d", r.file, r.start, r.end)
		}
	}
	return strings.Join(out, ", ")
}

// RulesJSON writes the requirements as one JSON document.
func RulesJSON(w io.Writer, meta RulesMeta, reqs []rules.Requirement) error {
	if reqs == nil {
		reqs = []rules.Requirement{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		RulesMeta
		Requirements []rules.Requirement `json:"requirements"`
	}{meta, reqs})
}
