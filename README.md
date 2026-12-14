# pr-preflight

Check a contribution against a repo's written rules before you open the PR.

Every project keeps its rules somewhere different: the target branch, DCO
sign-off, a CLA, changesets, an AI-use policy, "comment on the issue and wait
to be assigned", PR template sections, the exact lint commands CI runs. I kept
missing one of them. pr-preflight reads those files in a local clone and lists
the rules it found, each with the file and line it came from, then checks your
branch against the ones it can check automatically.

It doesn't decide whether your PR is any good. It only checks the rules the
maintainers wrote down.

**Status:** early work in progress. `rules` and `check` work; running the
repo's CI commands in Docker (`check --run`) is next.

## Usage

```sh
pr-preflight rules path/to/clone            # markdown, grouped by category
pr-preflight rules --json path/to/clone     # same, as JSON
```

It reads CONTRIBUTING files (root, `.github/`, `docs/`, `contributing*/`), PR
templates, `AGENTS.md`/`CLAUDE.md`/copilot instructions, `AI_POLICY*`, and the
configs for changesets, DCO/CLA bots, commitlint and husky. Every rule it
prints comes with the file and line it was found on. Matching is plain keyword
patterns, so it over-reports. Check the cited line before you act on a rule.

If the clone has `origin/HEAD`, the default branch is read from it, and a
documented target branch that differs from it is flagged. Otherwise pass
`--default-branch`.

### Checking your branch

```sh
pr-preflight check --body pr.md --issue 123 path/to/clone
```

This compares the current branch with the target branch: the documented
target, or `--base`, or the default branch. Then it reports:

- ✅ / ❌ for what it can decide from git and your PR description: target
  branch, `Signed-off-by` on every commit (if DCO is required), commit
  message format (conventional commits or a documented length limit), a
  changeset file (if the repo uses `.changeset/`), PR template sections filled
  in (`--body`), tests changed when source changed, the issue linked
  (`--issue`), and AI disclosure if you say you used AI (`--ai-used`).
- ⚠️ for everything else the repo wrote down (CLA, "open an issue first",
  squash rules, commands to run...), with the lines to read.

`--online` looks up the issue's assignee on GitHub (a read-only API call,
using `GITHUB_TOKEN` if it's set). Nothing else touches the network.

Exit codes: 0 if nothing failed (warnings don't count), 1 if a check failed,
2 for a usage error (bad flag, not a git repo, base branch not found), 3 if
pr-preflight itself hit an error.

## Development

Everything runs in Docker:

```sh
docker build -f Dockerfile.dev -t pr-preflight-dev .
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev go test -race ./...
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev golangci-lint run
```

## License

MIT. See [LICENSE](LICENSE).
