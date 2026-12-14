// Package sources finds the files in a repository that hold its contributing
// rules: CONTRIBUTING docs, PR templates, agent instruction files, AI policies,
// CI workflows and the config files of DCO/CLA/changeset/commitlint tooling.
package sources

import (
	"bufio"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Kind says what a source file is.
type Kind string

// Source kinds.
const (
	Contributing  Kind = "contributing"
	PRTemplate    Kind = "pr-template"
	Agents        Kind = "agents"
	AIPolicy      Kind = "ai-policy"
	CodeOfConduct Kind = "code-of-conduct"
	Workflow      Kind = "workflow"
	Changeset     Kind = "changeset-config"
	DCO           Kind = "dco-config"
	CLA           Kind = "cla-config"
	Commitlint    Kind = "commitlint-config"
	GitHooks      Kind = "git-hooks"
	Makefile      Kind = "makefile"
)

// Prose reports whether the kind is written for people (and so goes through
// the text rule extractor), as opposed to a config file.
func (k Kind) Prose() bool {
	switch k {
	case Contributing, PRTemplate, Agents, AIPolicy:
		return true
	}
	return false
}

// RuleSource reports whether rules are extracted from this kind today.
// Workflows, the Makefile and the Code of Conduct are collected but not yet
// turned into rules (workflows are read by the CI step later).
func (k Kind) RuleSource() bool {
	switch k {
	case Workflow, Makefile, CodeOfConduct:
		return false
	}
	return true
}

// Source is one collected file.
type Source struct {
	Path  string // slash-separated, relative to the repo root
	Kind  Kind
	Lines []string
}

// maxFileSize skips anything unreasonably large for a rules file.
const maxFileSize = 2 << 20

// Collect returns the rule sources under root, sorted by path. Missing
// optional locations are not an error.
func Collect(root string) ([]Source, error) {
	var out []Source
	add := func(rel string, k Kind) error {
		p := filepath.Join(root, filepath.FromSlash(rel))
		// Lstat, not Stat: a symlinked rules file could point outside the repo.
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxFileSize {
			return nil
		}
		lines, err := readLines(p)
		if err != nil {
			return err
		}
		out = append(out, Source{Path: rel, Kind: k, Lines: lines})
		return nil
	}

	for _, dir := range []string{"", ".github", "docs"} {
		names, err := listDir(root, dir)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			rel := path.Join(dir, n.name)
			low := strings.ToLower(n.name)
			if n.dir {
				switch {
				case dir == ".github" && low == "pull_request_template":
					if err := addTree(root, rel, PRTemplate, add); err != nil {
						return nil, err
					}
				case dir == ".github" && low == "workflows":
					if err := addTree(root, rel, Workflow, add); err != nil {
						return nil, err
					}
				case dir == "" && strings.HasPrefix(low, "contributing"):
					// e.g. angular's contributing-docs/, next.js's contributing/
					if err := addTree(root, rel, Contributing, add); err != nil {
						return nil, err
					}
				case dir == "" && low == ".changeset":
					for _, f := range []string{"config.json"} {
						if err := add(path.Join(rel, f), Changeset); err != nil {
							return nil, err
						}
					}
				case dir == "" && low == ".husky":
					if err := addTree(root, rel, GitHooks, add); err != nil {
						return nil, err
					}
				}
				continue
			}
			k, ok := classify(dir, low)
			if !ok {
				continue
			}
			if err := add(rel, k); err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func classify(dir, low string) (Kind, bool) {
	isDoc := strings.HasSuffix(low, ".md") || strings.HasSuffix(low, ".rst") ||
		strings.HasSuffix(low, ".txt") || !strings.Contains(low, ".")
	switch {
	case strings.HasPrefix(low, "contributing") && isDoc:
		return Contributing, true
	case strings.HasPrefix(low, "pull_request_template") && isDoc:
		return PRTemplate, true
	case strings.HasPrefix(low, "code_of_conduct") && isDoc:
		return CodeOfConduct, true
	case strings.HasPrefix(low, "ai_policy") && isDoc:
		return AIPolicy, true
	}
	if dir == "" && (low == "agents.md" || low == "claude.md") {
		return Agents, true
	}
	if dir == ".github" && low == "copilot-instructions.md" {
		return Agents, true
	}
	switch {
	case dir == ".github" && low == "dco.yml":
		return DCO, true
	case (dir == ".github" && low == "cla.yml") || (dir == "" && (low == "cla.json" || low == ".clabot")):
		return CLA, true
	case dir == "" && (strings.HasPrefix(low, "commitlint.config.") || strings.HasPrefix(low, ".commitlintrc")):
		return Commitlint, true
	case dir == "" && (low == "lefthook.yml" || low == ".lefthook.yml"):
		return GitHooks, true
	case dir == "" && low == "makefile":
		return Makefile, true
	}
	return "", false
}

type entry struct {
	name string
	dir  bool
}

func listDir(root, rel string) ([]entry, error) {
	dir := filepath.Join(root, filepath.FromSlash(rel))
	if rel != "" {
		// Don't follow a symlinked .github or docs out of the repo.
		if fi, err := os.Lstat(dir); err != nil || fi.Mode()&fs.ModeSymlink != 0 {
			return nil, nil
		}
	}
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, e := range ents {
		if e.Type()&fs.ModeSymlink != 0 {
			continue
		}
		out = append(out, entry{e.Name(), e.IsDir()})
	}
	return out, nil
}

// addTree adds every text file under rel. Workflows keep only YAML; other
// trees keep only docs (and, for hooks, extensionless scripts).
func addTree(root, rel string, k Kind, add func(string, Kind) error) error {
	return filepath.WalkDir(filepath.Join(root, filepath.FromSlash(rel)), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip what we can't read instead of failing the whole run.
			if d != nil && d.IsDir() && p != filepath.Join(root, filepath.FromSlash(rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		r, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		r = filepath.ToSlash(r)
		low := strings.ToLower(d.Name())
		ext := path.Ext(low)
		switch k {
		case Workflow:
			if ext != ".yml" && ext != ".yaml" {
				return nil
			}
		case GitHooks:
			if ext != "" {
				return nil
			}
		default:
			if ext != ".md" && ext != ".rst" && ext != ".txt" {
				return nil
			}
		}
		return add(r, k)
	})
}

func readLines(p string) ([]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), maxFileSize)
	for sc.Scan() {
		out = append(out, strings.TrimSuffix(sc.Text(), "\r"))
	}
	return out, sc.Err()
}
