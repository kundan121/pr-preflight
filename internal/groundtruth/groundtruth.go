// Package groundtruth loads the hand-written rule lists in testdata/groundtruth
// that the rule extractor is scored against. See docs/ground-truth.md.
package groundtruth

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Categories is the fixed vocabulary from docs/ground-truth.md.
var Categories = map[string]bool{
	"target-branch":  true,
	"dco-signoff":    true,
	"cla":            true,
	"changeset":      true,
	"commit-format":  true,
	"commit-hygiene": true,
	"issue-first":    true,
	"assignment":     true,
	"linked-issue":   true,
	"ai-disclosure":  true,
	"pr-template":    true,
	"pr-scope":       true,
	"tests-required": true,
	"docs-required":  true,
	"lint-format":    true,
	"test-commands":  true,
	"ci-green":       true,
	"other":          true,
}

// Evidence points at the line a rule was written on.
type Evidence struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Quote string `json:"quote"`
}

// Requirement is one hand-written rule.
type Requirement struct {
	ID       string     `json:"id"`
	Category string     `json:"category"`
	Strength string     `json:"strength"`
	Text     string     `json:"text"`
	Evidence []Evidence `json:"evidence"`
}

// Repo is the ground truth for one corpus repo.
type Repo struct {
	Repo         string        `json:"repo"`
	Commit       string        `json:"commit"`
	Requirements []Requirement `json:"requirements"`
}

// Load reads one ground-truth file.
func Load(path string) (*Repo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Repo
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &r, nil
}

// LoadDir reads every *.json file in dir, sorted by name.
func LoadDir(dir string) ([]*Repo, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []*Repo
	for _, p := range paths {
		r, err := Load(p)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// Validate checks the ground truth against the copied corpus files in repoRoot
// (testdata/corpus/<name>/repo): known categories and strengths, unique IDs,
// and every evidence quote present on the cited line. It returns all problems found.
func (r *Repo) Validate(repoRoot string) []error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if len(r.Requirements) == 0 {
		bad("%s: no requirements", r.Repo)
	}
	lines := map[string][]string{}
	seen := map[string]bool{}
	for _, q := range r.Requirements {
		if q.ID == "" || seen[q.ID] {
			bad("%s: missing or duplicate id %q", r.Repo, q.ID)
		}
		seen[q.ID] = true
		if !Categories[q.Category] {
			bad("%s: unknown category %q", q.ID, q.Category)
		}
		if q.Strength != "must" && q.Strength != "should" {
			bad("%s: strength must be must or should, got %q", q.ID, q.Strength)
		}
		if strings.TrimSpace(q.Text) == "" {
			bad("%s: empty text", q.ID)
		}
		if len(q.Evidence) == 0 {
			bad("%s: no evidence", q.ID)
		}
		for _, ev := range q.Evidence {
			fl, ok := lines[ev.File]
			if !ok {
				var err error
				fl, err = readLines(filepath.Join(repoRoot, filepath.FromSlash(ev.File)))
				if err != nil {
					bad("%s: %v", q.ID, err)
					continue
				}
				lines[ev.File] = fl
			}
			if ev.Line < 1 || ev.Line > len(fl) {
				bad("%s: %s:%d out of range (%d lines)", q.ID, ev.File, ev.Line, len(fl))
				continue
			}
			if strings.TrimSpace(ev.Quote) == "" || !strings.Contains(fl[ev.Line-1], ev.Quote) {
				bad("%s: %s:%d does not contain %q", q.ID, ev.File, ev.Line, ev.Quote)
			}
		}
	}
	return errs
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		out = append(out, strings.TrimSuffix(sc.Text(), "\r"))
	}
	return out, sc.Err()
}
