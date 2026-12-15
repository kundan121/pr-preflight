# pr-preflight

Before you open that PR, check it against the rules the maintainers actually
wrote.

![pr-preflight check on a branch of kestra's contributing files](docs/demo.gif)

Every project has its own rules, written down in different places: the target
branch, DCO sign-off, a CLA, changesets, an AI-use policy, "comment on the issue and wait
to be assigned", PR template sections, the exact lint commands CI runs. I kept
missing one of them. pr-preflight reads those files in a local clone and lists
the rules it found, each with the file and line it came from. Then it checks
your branch against the ones it can check automatically, and can run the CI's
lint and test commands in Docker.

**It doesn't decide whether your PR is any good. It only checks the rules the
maintainers wrote down.** There's no LLM inside it: every result points at a
line in the repo, so you can check it yourself.

**Status:** v0.1.0 is the first release. `rules`, `check`, `check --run`, the
agent skill and release packaging work. So far I've only tried the linux/amd64
binary myself.

## What it checks

| Check | Result | When it applies |
|---|---|---|
| Target branch | ✅/❌/⚠️ | the docs name a branch to target (`develop`, ...); ⚠️ when it assumes that branch, ✅/❌ when you pass `--base` |
| `Signed-off-by` on every commit | ✅/❌ | the repo asks for a DCO sign-off |
| Commit message format | ✅/❌ | the docs or commitlint ask for conventional commits or a length limit |
| Changeset file | ✅/❌ | the repo uses `.changeset/` |
| PR template sections filled in | ✅/❌ | the repo has a PR template and you pass `--body pr.md`; sections the template marks optional never fail |
| Linked issue | ✅/❌ | the docs ask for a linked issue, or you pass `--issue N`; needs `--body pr.md` |
| Assigned to the issue | ✅/❌ | the repo asks you to wait to be assigned, and you pass `--issue N --online --user LOGIN` (one read-only GitHub API call) |
| AI disclosure | ✅/❌ | the repo asks for disclosure and you pass `--ai-used --body pr.md` |
| Tests changed with source | ⚠️ | the repo asks for tests, and source changed but no tests did (most repos say "should", so it never fails) |
| CI lint/test commands | ✅/❌/⚠️ | with `--run`: the `run:` steps of the PR workflows, in Docker |
| Everything else | ⚠️ | CLA, "open an issue first", squash rules, commands to run... listed with the lines to read |

## Install

From v0.1, binaries for Linux, macOS and Windows (amd64 and arm64) are on the
[releases page](https://github.com/kundan121/pr-preflight/releases). You need
`git` on your PATH, and Docker if you want `check --run`.

With Go 1.23 or newer:

```sh
go install github.com/kundan121/pr-preflight/cmd/pr-preflight@latest
```

Or, from v0.1, the Docker image (amd64 and arm64), which has git and the docker
CLI in it:

```sh
docker run --rm -v "$PWD":/repo ghcr.io/kundan121/pr-preflight:<version> check /repo
# for check --run, also mount the Docker socket:
docker run --rm -v "$PWD":/repo -v /var/run/docker.sock:/var/run/docker.sock \
  ghcr.io/kundan121/pr-preflight:<version> check --run /repo
```

## Usage

### Listing the rules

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

This compares the current branch with the target branch (`--base`, else the
documented target, else the default branch) and reports the checks in the
table above. ❌ items come first, then ✅, then the ⚠️ ones to check by hand,
each with its evidence.

`--online` looks up the issue's assignee on GitHub (a read-only API call,
using `GITHUB_TOKEN` if it's set). Pass `--user LOGIN` too, so it can tell
whether the assignee is you. Apart from that and `--run`, nothing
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
  commands can't change your checkout. It is started with `--rm` and
  `no-new-privileges`, and stopped when the job ends.
- The network is on, because most test suites download dependencies. Use
  `--offline` to run with `--network none`. Submodules are cloned from your
  local checkout when you have one; `--offline` skips the ones you don't.
- Each step has a timeout: `--timeout` if you pass it, else the workflow's
  `timeout-minutes`, else 10 minutes. A job stops at its first failing step,
  like on GitHub, except for `continue-on-error` steps. Use `--job` to run
  only some jobs.
- Logs go to `.git/pr-preflight/logs/`. The Testing draft goes to
  `.git/pr-preflight/testing.md`, or wherever `--testing FILE` says.

**These are commands from the repo you cloned, and they run with network
access.** Docker keeps them off your files, but only run `--run` on repos you
would build anyway.

The Testing draft only lists commands that actually ran, with their real exit
codes. Everything else goes under "Not run" with the reason: an action that
only runs on GitHub (`golangci-lint-action`, `bake-action`...), a step that
needs Docker or the GitHub API, an expression like `${{ secrets.X }}`, a job
that runs on macOS or Windows, or a step that hit a command missing from the
image.

Failures are ❌ only when they point at the change. These are ⚠️ instead, with
the reason: a command missing from the image (a bare name like `pnpm`; a
missing `./scripts/x.sh` is a real failure) and failures after it in the same
job, a failure in a job that uses `services:` (they aren't started), a
`continue-on-error` step, a timeout, and `docker exec` errors (exit 125, or
137 when the process is killed).

`check` exits 0 if nothing failed (warnings don't count), 1 if a check failed,
2 for a usage error (bad flag, not a git repo, base branch not found), 3 if
pr-preflight itself hit an error.

## Agent skill

[`skill/SKILL.md`](skill/SKILL.md) is a skill for Claude Code and Codex. It
tells the agent to run `pr-preflight check --run` before opening a PR, fix the
❌ items, go through the ⚠️ ones, and write the Testing section only from
commands that actually ran. It also tells it not to add `Signed-off-by` or sign
a CLA for you, to always disclose AI use, not to post comments for you without
asking, and to stop if the repo doesn't take AI-written or outside PRs.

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

## Respect for maintainers

I built this for the contributor's side because maintainers shouldn't have to
install anything to get PRs that follow their rules. A few things follow from
that:

- It reads only what the maintainers published in the repo. It doesn't post
  comments, open issues or PRs, or contact anyone. Apart from `--run`,
  which runs the repo's own commands, its only network call is the read-only
  assignee lookup with `--online`.
- It's not a way to get a PR past review. A clean report means you followed
  the written rules, not that the change is wanted. If a project says "open
  an issue first" or "wait to be assigned", do that.
- It doesn't help hide AI use. If a repo asks for disclosure and you pass
  `--ai-used`, the check fails until your PR description has it. The skill
  always passes `--ai-used` and always discloses. If a repo doesn't take
  AI-written PRs, the skill tells the agent to stop.
- When the tool is unsure it says ⚠️ and points at the line, rather than
  guessing. If it reports a rule that isn't really there, that's a bug in
  pr-preflight, not something to pad your PR for.

## How accurate is it

I wrote down the rules of five repos by hand (docker/cli, ghostty, kestra,
magnitude, react: 78 rules, see [docs/ground-truth.md](docs/ground-truth.md))
and score the extractor against them in a test:

| repo | rules | found | recall | extracted | correct | precision |
|---|---|---|---|---|---|---|
| docker-cli | 19 | 18 | 95% | 48 | 27 | 56% |
| ghostty | 14 | 11 | 79% | 28 | 18 | 64% |
| kestra | 22 | 18 | 82% | 67 | 24 | 36% |
| magnitude | 10 | 10 | 100% | 15 | 10 | 67% |
| react | 13 | 13 | 100% | 13 | 12 | 92% |
| **total** | 78 | 70 | **90%** | 171 | 91 | **53%** |

These numbers flatter it: I tuned the patterns on the same five repos, so
expect lower recall on repos it hasn't seen. Precision is low mostly because
long `AGENTS.md` files produce many weak matches; that's the noise you'll see
in the ⚠️ list.

## Known gaps

- Steps run as root in the container, while GitHub runs them as a non-root
  user, so tests that expect a permission error can fail locally (three
  `cli/cli` config tests do).
- Only the first matrix combination runs. Composite actions and reusable
  workflows aren't followed. Conditions that depend on other jobs (`needs.*`)
  are assumed true and noted. A job that sets up two toolchains gets only the
  first in its image. `$GITHUB_ENV` and `$GITHUB_PATH` are writable but not
  read back.
- Only GitHub-style repos for now: no GitLab CI or `.gitlab/` templates.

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

The GIF is recorded with [vhs](https://github.com/charmbracelet/vhs) in
Docker:

```sh
docker run --rm -v "$PWD":/src -w /src -e CGO_ENABLED=0 pr-preflight-dev \
  go build -o dist/demo/pr-preflight ./cmd/pr-preflight
docker build -t pr-preflight-vhs docs/demo
docker run --rm -v "$PWD":/src -w /src pr-preflight-vhs docs/demo/demo.tape
```

## License

MIT. See [LICENSE](LICENSE). Uses [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml)
(MIT and Apache-2.0) to read workflow files.
