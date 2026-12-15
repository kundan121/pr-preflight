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

**Status:** early work in progress. `rules`, `check`, `check --run` and the
agent skill work, and release packaging is in place. There's no tagged release yet.

## Install

Binaries for Linux, macOS and Windows (amd64 and arm64) are on the
[releases page](https://github.com/kundan121/pr-preflight/releases). You need
`git` on your PATH, and Docker if you want `check --run`.

With Go 1.23 or newer:

```sh
go install github.com/kundan121/pr-preflight/cmd/pr-preflight@latest
```

Or the Docker image, which has git and the docker CLI in it:

```sh
docker run --rm -v "$PWD":/repo ghcr.io/kundan121/pr-preflight:<version> check /repo
# for check --run, also mount the Docker socket:
docker run --rm -v "$PWD":/repo -v /var/run/docker.sock:/var/run/docker.sock \
  ghcr.io/kundan121/pr-preflight:<version> check --run /repo
```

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
using `GITHUB_TOKEN` if it's set). Apart from that and `--run`, nothing
touches the network.

### Running the CI checks locally

```sh
pr-preflight ci path/to/clone              # what CI runs on PRs, and what can run locally
pr-preflight check --run path/to/clone     # run it in Docker and write a Testing draft
```

`ci` reads `.github/workflows/`, keeps the jobs that run on `pull_request`
and have a lint or test step, and lists their `run:` steps up to the last
lint/test one. The image comes from the job's `container:`, or from its setup
action (`setup-go`, `setup-node`, `setup-python`, `setup-java`, `setup-bun`,
Rust, Ruby, .NET) and the version it asks for, including `go.mod`, `.nvmrc`
and similar version files. With no setup action it falls back to
`buildpack-deps:bookworm`.

`check --run` runs those steps, one fresh container per job:

- The container gets a **copy of your last commit**: pr-preflight makes a
  local clone of `HEAD` in a temp directory and `docker cp`s that. Uncommitted
  edits, untracked files and your local `node_modules`/build output are left
  out, and it warns you if the tree is dirty. Nothing is mounted, so the
  commands can't change your checkout. It is started with
  `--rm` and `no-new-privileges`, and stopped when the job ends.
- The network is on, because most test suites download dependencies. Use
  `--offline` to run with `--network none`. Submodules are cloned from your
  local checkout when you have one; `--offline` skips the ones you don't.
- Each step has a timeout: the workflow's `timeout-minutes` if it sets one,
  else `--timeout` (default 10m). A job stops at its first failing step, like
  on GitHub, except for `continue-on-error` steps. Use `--job` to run only some
  jobs.
- Logs go to `.git/pr-preflight/logs/`. The Testing draft goes to
  `.git/pr-preflight/testing.md` (or `--testing FILE`).

**These are commands from the repo you cloned, and they run with network
access.** Docker keeps them off your files, but only run `--run` on repos you
would build anyway.

The Testing draft only lists commands that actually ran, with their real exit
codes. Everything else goes under "Not run" with the reason: an action that only
runs on GitHub (`golangci-lint-action`, `bake-action`...), a step that needs
Docker or the GitHub API, an expression like `${{ secrets.X }}`, a job that runs
on macOS or Windows, or a step that started but hit a command missing from the
image. A command missing from the image isn't counted as a failure, and the
job carries on with its next step (noted in the draft). Only bare command
names count as missing: a missing `./scripts/x.sh` is a file in the repo, so
that's a real failure.

Failures are ❌ only when they point at the change. These are ⚠️ instead, with
the reason: a failure later in a job where a command was missing from the
image, a failure in a job that uses `services:` (they aren't started), a
`continue-on-error` step, a timeout, and `docker exec` errors (exit 125, or 137
when the process is killed).

Known gaps: steps run as root in the container, while GitHub runs them as a
non-root user, so tests that expect a permission error can fail locally (three
`cli/cli` config tests do). Only the first matrix combination runs. Composite and reusable
workflows aren't followed. Conditions that depend on other jobs (`needs.*`)
are assumed true and noted. A job that sets up two toolchains gets only the
first in its image. `$GITHUB_ENV` and `$GITHUB_PATH` are writable but not
read back.

Exit codes: 0 if nothing failed (warnings don't count), 1 if a check failed,
2 for a usage error (bad flag, not a git repo, base branch not found), 3 if
pr-preflight itself hit an error.

## Agent skill

[`skill/SKILL.md`](skill/SKILL.md) is a skill for Claude Code and Codex. It
tells the agent to run `pr-preflight check --run` before opening a PR, fix the
❌ items, go through the ⚠️ ones, and write the Testing section only from
commands that actually ran. It also tells it not to add `Signed-off-by` or sign
a CLA for you, to always disclose AI use, not to post comments for you
without asking, and to stop if the repo doesn't take AI-written
or outside PRs.

The skill calls the `pr-preflight` binary, so install that first.

Claude Code, for all your projects:

```sh
mkdir -p ~/.claude/skills/pr-preflight
cp skill/SKILL.md ~/.claude/skills/pr-preflight/
```

or for one project, copy it to `.claude/skills/pr-preflight/SKILL.md` in that
repo instead.

Codex:

```sh
mkdir -p ~/.codex/skills/pr-preflight
cp skill/SKILL.md ~/.codex/skills/pr-preflight/
```

A test checks the frontmatter, and that every flag and subcommand the skill
mentions exists. I haven't yet tried the skill end to end in either agent.

## Development

Everything runs in Docker:

```sh
docker build -f Dockerfile.dev -t pr-preflight-dev .
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev go test -race ./...
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev golangci-lint run
```

The `check --run` test against a real Docker daemon is skipped unless
`PRP_DOCKER_TEST=1` is set. CI sets it. Locally, mount the Docker socket:

```sh
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -e PRP_DOCKER_TEST=1 \
  -v "$PWD":/src -w /src pr-preflight-dev go test ./internal/ci/
```

## License

MIT. See [LICENSE](LICENSE). Uses [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml)
(MIT and Apache-2.0) to read workflow files.
