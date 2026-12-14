package groundtruth

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../../testdata"

type manifestRow struct {
	name, repo, commit, branch, license, mode string
}

func readManifest(t *testing.T) []manifestRow {
	t.Helper()
	f, err := os.Open(filepath.Join(root, "corpus", "manifest.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []manifestRow
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 6 {
			t.Fatalf("manifest row has %d columns, want 6: %q", len(c), line)
		}
		rows = append(rows, manifestRow{c[0], c[1], c[2], c[3], c[4], c[5]})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// TestCorpusManifest checks that every mode=copy repo was copied with its
// source note and upstream licence, and nothing else sits in testdata/corpus.
func TestCorpusManifest(t *testing.T) {
	rows := readManifest(t)
	if len(rows) < 15 {
		t.Errorf("manifest has %d repos, want at least 15", len(rows))
	}
	copied := map[string]bool{}
	for _, r := range rows {
		if len(r.commit) != 40 {
			t.Errorf("%s: commit %q is not a full SHA", r.name, r.commit)
		}
		switch r.mode {
		case "copy":
			copied[r.name] = true
			dir := filepath.Join(root, "corpus", r.name)
			if _, err := os.Stat(filepath.Join(dir, "SOURCE.md")); err != nil {
				t.Errorf("%s: %v", r.name, err)
			}
			lic, _ := filepath.Glob(filepath.Join(dir, "UPSTREAM-*"))
			if len(lic) == 0 {
				t.Errorf("%s: no UPSTREAM-* licence copied", r.name)
			}
			if fi, err := os.Stat(filepath.Join(dir, "repo")); err != nil || !fi.IsDir() {
				t.Errorf("%s: repo/ missing", r.name)
			}
		case "fetch":
		default:
			t.Errorf("%s: unknown mode %q", r.name, r.mode)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, "corpus"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() && !copied[e.Name()] {
			t.Errorf("testdata/corpus/%s is not a mode=copy repo in the manifest", e.Name())
		}
	}
}

// TestGroundTruth validates every ground-truth file against the copied corpus.
func TestGroundTruth(t *testing.T) {
	repos, err := LoadDir(filepath.Join(root, "groundtruth"))
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) < 5 {
		t.Errorf("found %d ground-truth repos, want at least 5", len(repos))
	}
	commits := map[string]string{}
	modes := map[string]string{}
	for _, r := range readManifest(t) {
		commits[r.name] = r.commit
		modes[r.name] = r.mode
	}
	for _, r := range repos {
		t.Run(r.Repo, func(t *testing.T) {
			if modes[r.Repo] != "copy" {
				t.Fatalf("%s must be a mode=copy repo so CI can check it", r.Repo)
			}
			if r.Commit != commits[r.Repo] {
				t.Errorf("commit %s does not match manifest %s", r.Commit, commits[r.Repo])
			}
			for _, e := range r.Validate(filepath.Join(root, "corpus", r.Repo, "repo")) {
				t.Error(e)
			}
		})
	}
}

func TestValidateCatchesBadEvidence(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CONTRIBUTING.md"), []byte("# Hi\nPRs go against develop.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Repo{Repo: "x", Requirements: []Requirement{
		{ID: "x-01", Category: "target-branch", Strength: "must", Text: "develop",
			Evidence: []Evidence{{File: "CONTRIBUTING.md", Line: 2, Quote: "against develop"}}},
		{ID: "x-02", Category: "nope", Strength: "maybe", Text: "bad",
			Evidence: []Evidence{{File: "CONTRIBUTING.md", Line: 1, Quote: "develop"}}},
		{ID: "x-02", Category: "cla", Strength: "must", Text: "dup",
			Evidence: []Evidence{{File: "CONTRIBUTING.md", Line: 9, Quote: "x"}, {File: "MISSING.md", Line: 1, Quote: "x"}}},
	}}
	errs := r.Validate(dir)
	want := []string{"unknown category", "strength must be", "does not contain", "duplicate id", "out of range", "MISSING.md"}
	joined := ""
	for _, e := range errs {
		joined += e.Error() + "\n"
	}
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Errorf("expected an error containing %q, got:\n%s", w, joined)
		}
	}
	if strings.Contains(joined, "x-01") {
		t.Errorf("valid requirement x-01 was flagged:\n%s", joined)
	}
}
