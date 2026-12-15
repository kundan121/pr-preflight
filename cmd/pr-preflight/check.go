package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/kundan121/pr-preflight/internal/checks"
	"github.com/kundan121/pr-preflight/internal/ci"
	"github.com/kundan121/pr-preflight/internal/github"
	"github.com/kundan121/pr-preflight/internal/gitrepo"
	"github.com/kundan121/pr-preflight/internal/report"
	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

// Exit codes for check. 2 (usage error) is returned inline.
const (
	exitFail  = 1 // a check failed
	exitError = 3 // pr-preflight itself hit an error
)

// githubAPI is the API base URL; tests point it at a local server.
var githubAPI = "https://api.github.com"

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	defBranch := fs.String("default-branch", "", "default branch")
	base := fs.String("base", "", "target branch")
	bodyFile := fs.String("body", "", "PR description file")
	issue := fs.Int("issue", 0, "issue number")
	aiUsed := fs.Bool("ai-used", false, "AI tools were used")
	online := fs.Bool("online", false, "look up --issue on GitHub")
	user := fs.String("user", "", "your GitHub login")
	doRun := fs.Bool("run", false, "run CI commands in Docker")
	jobFilter := fs.String("job", "", "only jobs containing this text")
	timeout := fs.Duration("timeout", 10*time.Minute, "limit per command")
	offline := fs.Bool("offline", false, "no network in containers")
	testingFile := fs.String("testing", "", "where to write the Testing draft")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pr-preflight check: give at most one path")
		return 2
	}
	path := "."
	if fs.NArg() == 1 {
		path = fs.Arg(0)
	}
	repo := gitrepo.Repo{Dir: path}
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() || !repo.IsRepo() {
		fmt.Fprintf(stderr, "pr-preflight check: %s is not a git work tree\n", path)
		return 2
	}

	in := checks.Input{RepoDir: path, AIUsed: *aiUsed, Issue: *issue, Online: *online, User: *user}
	if *bodyFile != "" {
		b, err := os.ReadFile(*bodyFile)
		if err != nil {
			fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
			return 2
		}
		in.Body, in.HasBody = string(b), true
	}

	if *defBranch == "" {
		*defBranch = repo.DefaultBranch()
	}
	srcs, err := sources.Collect(path)
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	in.Sources = srcs
	in.Reqs = rules.Extract(srcs, rules.Options{DefaultBranch: *defBranch})

	// Base: --base, else the documented target, else the default branch.
	in.Base, in.BaseOrigin = *base, "--base"
	if in.Base == "" {
		for _, r := range in.Reqs {
			if r.Category == rules.TargetBranch && r.Branch != "" {
				in.Base, in.BaseOrigin = r.Branch, "documented target"
				break
			}
		}
	}
	if in.Base == "" {
		in.Base, in.BaseOrigin = *defBranch, "default branch"
	}
	if in.Base == "" {
		fmt.Fprintln(stderr, "pr-preflight check: can't tell which branch the PR targets; pass --base")
		return 2
	}
	baseRef, err := repo.ResolveBase(in.Base)
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v (try: git fetch origin %s)\n", err, in.Base)
		return 2
	}
	in.BaseRef = baseRef
	if in.Commits, err = repo.Commits(baseRef); err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	if in.Changed, err = repo.ChangedFiles(baseRef); err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}

	in.Slug = repo.GitHubSlug()
	if *online && *issue != 0 && in.Slug != "" {
		c := &github.Client{BaseURL: githubAPI, Token: os.Getenv("GITHUB_TOKEN")}
		in.IssueInfo, in.IssueErr = c.Issue(context.Background(), in.Slug, *issue)
	}

	if in.CI, err = ci.Load(path, ci.Options{Base: in.Base}); err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	in.CI.Filter(*jobFilter)
	if *doRun {
		// A --timeout given on the command line beats the workflow's
		// timeout-minutes: a slow machine needs more than a GitHub runner.
		forceTimeout := false
		fs.Visit(func(f *flag.Flag) { forceTimeout = forceTimeout || f.Name == "timeout" })
		if code := runCIJobs(&in, repo, ci.RunOptions{Timeout: *timeout, ForceTimeout: forceTimeout}, *offline, *testingFile, stderr); code != 0 {
			return code
		}
	}

	rs := checks.Run(in)
	meta := report.CheckMeta{Path: path, Branch: repo.CurrentBranch(), Base: in.Base, BaseRef: baseRef,
		BaseOrigin: in.BaseOrigin, Commits: len(in.Commits), Changed: len(in.Changed)}
	if *asJSON {
		err = report.CheckJSON(stdout, meta, rs)
	} else {
		err = report.CheckMarkdown(stdout, meta, rs)
	}
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	if checks.HasFailure(rs) {
		return exitFail
	}
	return 0
}

// newDocker is the Docker backend; tests replace it with a fake.
var newDocker = func(offline bool) dockerRunner { return ci.CLI{Offline: offline} }

type dockerRunner interface {
	ci.Docker
	Available(ctx context.Context) error
}

// runCIJobs runs the planned CI commands and writes the Testing draft. It
// returns a non-zero exit code only when it couldn't run at all.
func runCIJobs(in *checks.Input, repo gitrepo.Repo, opt ci.RunOptions, offline bool, testingFile string, stderr io.Writer) int {
	d := newDocker(offline)
	ctx := context.Background()
	if len(in.CI.Jobs) > 0 {
		if err := d.Available(ctx); err != nil {
			fmt.Fprintf(stderr, "pr-preflight check: --run needs Docker: %v\n", err)
			return exitError
		}
	}
	outDir := filepath.Join(os.TempDir(), "pr-preflight")
	if gd, err := repo.GitDir(); err == nil {
		outDir = filepath.Join(gd, "pr-preflight")
	}
	// Run on a clean clone of HEAD, not the working tree: local edits,
	// untracked files and host build output (node_modules built for another
	// OS) would make the Testing draft describe something other than the PR.
	tmp, err := os.MkdirTemp("", "pr-preflight-")
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	defer os.RemoveAll(tmp)
	snap := filepath.Join(tmp, "repo")
	sha, err := repo.Snapshot(snap)
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: --run needs a commit to run on: %v\n", err)
		return exitError
	}
	if err := repo.InitSubmodules(snap, offline); err != nil {
		fmt.Fprintf(stderr, "pr-preflight: couldn't check out submodules, steps that need them may fail: %v\n", err)
	}
	in.CICommit, in.CIDirty = sha[:12], repo.Dirty()
	if in.CIDirty {
		fmt.Fprintf(stderr, "pr-preflight: the working tree has uncommitted changes; running on commit %s without them\n", in.CICommit)
	}
	in.CIRan = true
	opt.RepoDir, opt.LogDir, opt.Progress = snap, filepath.Join(outDir, "logs"), stderr
	in.CIResults = ci.Run(ctx, d, in.CI, opt)
	if testingFile == "" {
		testingFile = filepath.Join(outDir, "testing.md")
	}
	if err := os.MkdirAll(filepath.Dir(testingFile), 0o755); err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	f, err := os.Create(testingFile)
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	defer f.Close()
	if err := report.TestingMarkdown(f, report.TestingMeta{Version: version, Commit: in.CICommit, Dirty: in.CIDirty}, in.CIResults, in.CI.Skipped); err != nil {
		fmt.Fprintf(stderr, "pr-preflight check: %v\n", err)
		return exitError
	}
	in.TestingFile = testingFile
	return 0
}

func runCI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ci", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	jobFilter := fs.String("job", "", "only jobs containing this text")
	base := fs.String("base", "", "target branch, for github.base_ref")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pr-preflight ci: give at most one path")
		return 2
	}
	path := "."
	if fs.NArg() == 1 {
		path = fs.Arg(0)
	}
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
		fmt.Fprintf(stderr, "pr-preflight ci: %s is not a directory\n", path)
		return 2
	}
	p, err := ci.Load(path, ci.Options{Base: *base})
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight ci: %v\n", err)
		return exitError
	}
	p.Filter(*jobFilter)
	if *asJSON {
		err = report.PlanJSON(stdout, p)
	} else {
		err = report.PlanMarkdown(stdout, path, p)
	}
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight ci: %v\n", err)
		return exitError
	}
	return 0
}
