package report

import (
	"bufio"
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

var update = flag.Bool("update", false, "rewrite testdata/golden files")

const testdata = "../../testdata"

// TestGolden runs `rules` on every committed corpus repo and compares the
// markdown report with testdata/golden/<name>.md. After an intended change,
// regenerate with: go test ./internal/report -run TestGolden -update
func TestGolden(t *testing.T) {
	f, err := os.Open(filepath.Join(testdata, "corpus", "manifest.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) != 6 || strings.HasPrefix(c[0], "#") || c[5] != "copy" {
			continue
		}
		name, branch := c[0], c[3]
		n++
		t.Run(name, func(t *testing.T) {
			srcs, err := sources.Collect(filepath.Join(testdata, "corpus", name, "repo"))
			if err != nil {
				t.Fatal(err)
			}
			reqs := rules.Extract(srcs, rules.Options{DefaultBranch: branch})
			meta := RulesMeta{Path: name, DefaultBranch: branch}
			for _, s := range srcs {
				if s.Kind.RuleSource() {
					meta.Sources = append(meta.Sources, s.Path)
				}
			}
			var got bytes.Buffer
			if err := RulesMarkdown(&got, meta, reqs); err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join(testdata, "golden", name+".md")
			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("output differs from %s; run with -update if the change is intended", golden)
			}
		})
	}
	if n < 15 {
		t.Errorf("only %d copied corpus repos found, want 15", n)
	}
}

func TestCompactLocs(t *testing.T) {
	got := compactLocs([]string{"a.md:3", "a.md:4", "a.md:5", "a.md:9", "b.md:4"})
	if want := "a.md:3-5, a.md:9, b.md:4"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRulesMarkdownEmpty(t *testing.T) {
	var b bytes.Buffer
	if err := RulesMarkdown(&b, RulesMeta{Path: "x"}, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "No rules found") {
		t.Errorf("empty report should say no rules were found:\n%s", b.String())
	}
}
