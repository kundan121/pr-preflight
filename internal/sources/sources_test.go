package sources

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCollect(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"CONTRIBUTING.md":                         "# Contributing\r\nSign off.\n",
		".github/PULL_REQUEST_TEMPLATE.md":        "## Summary\n",
		".github/PULL_REQUEST_TEMPLATE/bugfix.md": "## Bug\n",
		".github/workflows/ci.yml":                "on: pull_request\n",
		".github/workflows/README.md":             "not a workflow\n",
		".github/dco.yml":                         "require:\n",
		".github/copilot-instructions.md":         "x\n",
		"docs/contributing.md":                    "x\n",
		"contributing-docs/commits.md":            "x\n",
		"contributing-docs/logo.png":              "x",
		"AGENTS.md":                               "x\n",
		"AI_POLICY.md":                            "x\n",
		"CODE_OF_CONDUCT.md":                      "x\n",
		".changeset/config.json":                  "{}\n",
		".changeset/brave-cat.md":                 "x\n",
		".husky/commit-msg":                       "npx commitlint --edit\n",
		"commitlint.config.js":                    "module.exports = {}\n",
		"Makefile":                                "test:\n",
		"README.md":                               "ignored\n",
		"src/CONTRIBUTING.md":                     "ignored: not a known location\n",
	}
	for rel, body := range files {
		write(t, root, rel, body)
	}
	srcs, err := Collect(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Kind{}
	for _, s := range srcs {
		got[s.Path] = s.Kind
	}
	want := map[string]Kind{
		"CONTRIBUTING.md":                         Contributing,
		".github/PULL_REQUEST_TEMPLATE.md":        PRTemplate,
		".github/PULL_REQUEST_TEMPLATE/bugfix.md": PRTemplate,
		".github/workflows/ci.yml":                Workflow,
		".github/dco.yml":                         DCO,
		".github/copilot-instructions.md":         Agents,
		"docs/contributing.md":                    Contributing,
		"contributing-docs/commits.md":            Contributing,
		"AGENTS.md":                               Agents,
		"AI_POLICY.md":                            AIPolicy,
		"CODE_OF_CONDUCT.md":                      CodeOfConduct,
		".changeset/config.json":                  Changeset,
		".husky/commit-msg":                       GitHooks,
		"commitlint.config.js":                    Commitlint,
		"Makefile":                                Makefile,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Collect kinds:\n got  %v\n want %v", got, want)
	}
	for _, s := range srcs {
		if s.Path == "CONTRIBUTING.md" && !reflect.DeepEqual(s.Lines, []string{"# Contributing", "Sign off."}) {
			t.Errorf("CRLF not stripped: %q", s.Lines)
		}
	}
}

func TestCollectEmptyRepo(t *testing.T) {
	srcs, err := Collect(t.TempDir())
	if err != nil || len(srcs) != 0 {
		t.Errorf("empty repo: got %v, %v", srcs, err)
	}
}

func TestProse(t *testing.T) {
	for _, k := range []Kind{Contributing, PRTemplate, Agents, AIPolicy} {
		if !k.Prose() {
			t.Errorf("%s should be prose", k)
		}
	}
	for _, k := range []Kind{CodeOfConduct, Workflow, DCO, Makefile} {
		if k.Prose() {
			t.Errorf("%s should not be prose", k)
		}
	}
}

func TestCollectSkipsSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	write(t, outside, "secret.json", "outside the repo\n")
	write(t, outside, "CONTRIBUTING.md", "outside\n")
	if err := os.MkdirAll(filepath.Join(root, ".changeset"), 0o755); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		filepath.Join(root, ".changeset", "config.json"): filepath.Join(outside, "secret.json"),
		filepath.Join(root, "docs"):                      outside,
	}
	for link, target := range links {
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("symlinks not supported here: %v", err)
		}
	}
	srcs, err := Collect(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(srcs) != 0 {
		t.Errorf("symlinked files were collected: %+v", srcs)
	}
}

func TestRuleSource(t *testing.T) {
	for _, k := range []Kind{Workflow, Makefile, CodeOfConduct} {
		if k.RuleSource() {
			t.Errorf("%s should not count as a rule source yet", k)
		}
	}
	for _, k := range []Kind{Contributing, PRTemplate, Changeset, DCO, GitHooks} {
		if !k.RuleSource() {
			t.Errorf("%s should count as a rule source", k)
		}
	}
}
