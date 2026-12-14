package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/kundan121/pr-preflight/internal/checks"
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
