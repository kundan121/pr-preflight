package rules

import "github.com/kundan121/pr-preflight/internal/groundtruth"

// lineWindow is how far apart two evidence lines may be and still match
// (docs/ground-truth.md).
const lineWindow = 3

// Score compares extracted requirements with the hand-written ground truth.
type Score struct {
	Repo      string
	Truth     int      // ground-truth rules
	Found     int      // ground-truth rules matched by at least one requirement
	Extracted int      // requirements extracted
	Correct   int      // requirements that match at least one ground-truth rule
	Missed    []string // IDs of ground-truth rules nobody matched
}

// Recall is Found / Truth.
func (s Score) Recall() float64 { return ratio(s.Found, s.Truth) }

// Precision is Correct / Extracted.
func (s Score) Precision() float64 { return ratio(s.Correct, s.Extracted) }

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// Matches reports whether an extracted requirement matches a ground-truth
// rule: same category and one evidence pair in the same file within
// lineWindow lines.
func Matches(r Requirement, g groundtruth.Requirement) bool {
	if r.Category != g.Category {
		return false
	}
	for _, a := range r.Evidence {
		for _, b := range g.Evidence {
			d := a.Line - b.Line
			if a.File == b.File && d <= lineWindow && d >= -lineWindow {
				return true
			}
		}
	}
	return false
}

// ScoreRepo scores reqs against one ground-truth repo.
func ScoreRepo(reqs []Requirement, gt *groundtruth.Repo) Score {
	s := Score{Repo: gt.Repo, Truth: len(gt.Requirements), Extracted: len(reqs)}
	correct := make([]bool, len(reqs))
	for _, g := range gt.Requirements {
		hit := false
		for i, r := range reqs {
			if Matches(r, g) {
				hit = true
				correct[i] = true
			}
		}
		if hit {
			s.Found++
		} else {
			s.Missed = append(s.Missed, g.ID)
		}
	}
	for _, c := range correct {
		if c {
			s.Correct++
		}
	}
	return s
}
