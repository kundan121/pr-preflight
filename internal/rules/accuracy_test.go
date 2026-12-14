package rules

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/groundtruth"
	"github.com/kundan121/pr-preflight/internal/sources"
)

const testdata = "../../testdata"

// minRecall is the phase 1 target. The test fails if overall recall drops
// below it, so a pattern change can't quietly make things worse.
const minRecall = 0.80

// TestAccuracy scores the extractor against the hand-written ground truth and
// prints the table used in the PR description (go test -v -run TestAccuracy).
func TestAccuracy(t *testing.T) {
	gts, err := groundtruth.LoadDir(filepath.Join(testdata, "groundtruth"))
	if err != nil {
		t.Fatal(err)
	}
	var total Score
	var b strings.Builder
	b.WriteString("\n| repo | rules | found | recall | extracted | correct | precision |\n|---|---|---|---|---|---|---|\n")
	for _, gt := range gts {
		srcs, err := sources.Collect(filepath.Join(testdata, "corpus", gt.Repo, "repo"))
		if err != nil {
			t.Fatal(err)
		}
		s := ScoreRepo(Extract(srcs, Options{}), gt)
		fmt.Fprintf(&b, "| %s | %d | %d | %.0f%% | %d | %d | %.0f%% |\n",
			s.Repo, s.Truth, s.Found, 100*s.Recall(), s.Extracted, s.Correct, 100*s.Precision())
		if len(s.Missed) > 0 {
			t.Logf("%s missed: %s", s.Repo, strings.Join(s.Missed, ", "))
		}
		total.Truth += s.Truth
		total.Found += s.Found
		total.Extracted += s.Extracted
		total.Correct += s.Correct
	}
	fmt.Fprintf(&b, "| **total** | %d | %d | **%.0f%%** | %d | %d | **%.0f%%** |\n",
		total.Truth, total.Found, 100*total.Recall(), total.Extracted, total.Correct, 100*total.Precision())
	t.Log(b.String())
	if total.Recall() < minRecall {
		t.Errorf("overall recall %.1f%% is below the %.0f%% target", 100*total.Recall(), 100*minRecall)
	}
}
