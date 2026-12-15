package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/kundan121/pr-preflight/internal/checks"
	"github.com/kundan121/pr-preflight/internal/rules"
)

// CheckMeta describes a check run, for the report header.
type CheckMeta struct {
	Path       string `json:"path"`
	Branch     string `json:"branch,omitempty"`
	Base       string `json:"base"`
	BaseRef    string `json:"base_ref"`
	BaseOrigin string `json:"base_origin"`
	Commits    int    `json:"commits"`
	Changed    int    `json:"files_changed"`
}

var icon = map[checks.Status]string{
	checks.Pass:   "✅",
	checks.Fail:   "❌",
	checks.Manual: "⚠️",
}

// CheckMarkdown writes the checklist: failures first, then passes, then the
// items to check by hand. Checks that don't apply are listed in one line.
func CheckMarkdown(w io.Writer, meta CheckMeta, rs []checks.Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# pr-preflight check: %s\n\n", meta.Path)
	branch := meta.Branch
	if branch == "" {
		branch = "HEAD"
	}
	fmt.Fprintf(&b, "Branch `%s` against `%s` (%s, ref `%s`): %s, %s changed.\n\n",
		branch, meta.Base, meta.BaseOrigin, meta.BaseRef, plural(meta.Commits, "commit"), plural(meta.Changed, "file"))

	count := map[checks.Status]int{}
	for _, r := range rs {
		count[r.Status]++
	}
	fmt.Fprintf(&b, "✅ %d passed · ❌ %d failed · ⚠️ %d to check by hand\n", count[checks.Pass], count[checks.Fail], count[checks.Manual])
	b.WriteString("\nThis checks the rules the repo wrote down. It doesn't tell you whether the change itself is good.\n")

	for _, st := range []checks.Status{checks.Fail, checks.Pass, checks.Manual} {
		for _, r := range rs {
			if r.Status != st {
				continue
			}
			fmt.Fprintf(&b, "\n## %s %s: %s\n", icon[st], r.Check, r.Summary)
			if len(r.Details) > 0 {
				b.WriteString("\n")
				for _, d := range r.Details {
					fmt.Fprintf(&b, "- %s\n", d)
				}
			}
			if len(r.Evidence) > 0 {
				fmt.Fprintf(&b, "\nEvidence: %s\n", evidenceLocs(r.Evidence))
			}
		}
	}
	var skipped []string
	for _, r := range rs {
		if r.Status == checks.Skip {
			skipped = append(skipped, r.Check)
		}
	}
	if len(skipped) > 0 {
		fmt.Fprintf(&b, "\nNot applicable (no such rule in this repo): %s\n", strings.Join(skipped, ", "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// evidenceLocs lists distinct locations, capped so a long policy doesn't
// swamp the report.
func evidenceLocs(ev []rules.Evidence) string {
	const maxLocs = 8
	seen := map[string]bool{}
	var locs []string
	for _, e := range ev {
		l := fmt.Sprintf("%s:%d", e.File, e.Line)
		if !seen[l] {
			seen[l] = true
			locs = append(locs, l)
		}
	}
	s := compactLocs(locs)
	parts := strings.Split(s, ", ")
	if len(parts) > maxLocs {
		s = strings.Join(parts[:maxLocs], ", ") + fmt.Sprintf(" and %d more", len(parts)-maxLocs)
	}
	return s
}

// CheckJSON writes the results as one JSON document.
func CheckJSON(w io.Writer, meta CheckMeta, rs []checks.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		CheckMeta
		Failed  bool            `json:"failed"`
		Results []checks.Result `json:"results"`
	}{meta, checks.HasFailure(rs), rs})
}

// plural formats a count with a noun: "1 commit", "3 commits".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
