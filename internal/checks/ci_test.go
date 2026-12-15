package checks

import (
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/ci"
)

func ciPlan() *ci.Plan {
	return &ci.Plan{Jobs: []ci.Job{{Workflow: ".github/workflows/ci.yml", ID: "test", Steps: []ci.Step{
		{Run: "go vet ./...", Kind: ci.KindLint},
		{Uses: "golangci/golangci-lint-action", Skip: "GitHub action; runs only on GitHub"},
		{Run: "go test ./...\ngo test -race ./...", Kind: ci.KindTest},
	}}}}
}

func TestCICommands(t *testing.T) {
	expect(t, ciCommands(Input{}), Skip, "no CI job")
	expect(t, ciCommands(Input{CI: &ci.Plan{}}), Skip, "no CI job")

	r := ciCommands(Input{CI: ciPlan()})
	expect(t, r, Manual, "CI runs 2 commands on PRs (ci.yml / test); run them, or rerun with --run")
	if !strings.Contains(r.Summary, "(1 more can't run locally)") || strings.Join(r.Details, "|") != "ci.yml / test: `go vet ./...`|ci.yml / test: `go test ./...` (+1 line)" {
		t.Errorf("plan result = %q %v", r.Summary, r.Details)
	}

	one := ciPlan()
	one.Jobs[0].Steps = one.Jobs[0].Steps[:1]
	expect(t, ciCommands(Input{CI: one}), Manual, "CI runs 1 command on PRs (ci.yml / test); run it, or rerun with --run to run it in Docker")

	p := ciPlan()
	steps := p.Jobs[0].Steps
	ok := []ci.JobOutcome{{Job: p.Jobs[0], Steps: []ci.Outcome{
		{Step: steps[0], Ran: true}, {Step: steps[1], Why: steps[1].Skip}, {Step: steps[2], Ran: true},
	}}}
	r = ciCommands(Input{CI: p, CIRan: true, CIResults: ok, TestingFile: "/r/.git/pr-preflight/testing.md"})
	expect(t, r, Pass, "all 2 CI commands that could run passed in Docker; 1 not run")
	if len(r.Details) != 1 || r.Details[0] != "Draft Testing section: /r/.git/pr-preflight/testing.md" {
		t.Errorf("details = %v", r.Details)
	}

	bad := []ci.JobOutcome{{Job: p.Jobs[0], Steps: []ci.Outcome{
		{Step: steps[0], Ran: true, Exit: 1, Log: "/l/01.log"}, {Step: steps[1], Why: "x"}, {Step: steps[2], Why: "an earlier step in the job failed"},
	}}}
	r = ciCommands(Input{CI: p, CIRan: true, CIResults: bad})
	expect(t, r, Fail, "1 of 1 CI command failed in Docker")
	if r.Details[0] != "ci.yml / test: `go vet ./...` exit 1 (log: /l/01.log)" {
		t.Errorf("details = %v", r.Details)
	}

	// A command missing from the image is not counted as a failure.
	missing := []ci.JobOutcome{{Job: p.Jobs[0], Steps: []ci.Outcome{
		{Step: steps[0], Ran: true}, {Step: steps[2], Ran: true, Exit: 127, Missing: "make"},
	}}}
	expect(t, ciCommands(Input{CI: p, CIRan: true, CIResults: missing}), Pass, "the 1 CI command that could run passed in Docker; 1 not run")

	// Environment-suspect failures are ⚠️, not ❌; a dirty tree is mentioned.
	shaky := []ci.JobOutcome{{Job: p.Jobs[0], Steps: []ci.Outcome{
		{Step: steps[0], Ran: true}, {Step: steps[2], Ran: true, Exit: 1, Doubt: "the job uses services (pg) that weren't started", Log: "/l/2.log"},
	}}}
	r = ciCommands(Input{CI: p, CIRan: true, CIResults: shaky, CIDirty: true, CICommit: "abc123"})
	expect(t, r, Manual, "1 of 2 CI commands failed in Docker, in ways that may not be your change")
	expect(t, r, Manual, "allowed to fail); check it")
	if r.Details[0] != "ci.yml / test: `go test ./...` (+1 line) exit 1, not counted: the job uses services (pg) that weren't started (log: /l/2.log)" ||
		!strings.Contains(r.Details[1], "the run used the last commit (abc123)") {
		t.Errorf("details = %v", r.Details)
	}

	none := []ci.JobOutcome{{Job: p.Jobs[0], Steps: []ci.Outcome{{Step: steps[0], Why: "container didn't start: x"}}}}
	expect(t, ciCommands(Input{CI: p, CIRan: true, CIResults: none}), Manual, "none of the CI commands could run")
}
