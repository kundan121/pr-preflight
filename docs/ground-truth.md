# Ground truth for the accuracy test

`testdata/groundtruth/<name>.json` lists, by hand, the rules a contributor has to
follow to get a PR accepted in that corpus repo. The rule extractor (phase 1) is
scored against these files: recall is the share of ground-truth rules it finds,
precision is the share of its output that matches a ground-truth rule.

The ground truth was written by reading the copied files in
`testdata/corpus/<name>/repo/` at the pinned commit. It only covers what is
written in those files. Rules that live elsewhere (a website, a wiki, another
repo) are left out, even if a file links to them.

## What counts as a rule

A rule is something a PR author is told to do or not do, about the PR itself:
the branch, commits, description, tests, checks, process before opening. It
counts when the text says must/should/please/required/don't, or describes the
expected process plainly ("PRs go against `develop`").

AGENTS.md, CLAUDE.md and similar files are read the same way. An instruction
there counts only if it's about what the PR contains or what has to happen
before it's opened (e.g. "never commit generated output by hand", "run
`npm run lint` before pushing"). How an agent should work inside the repo
(which tool to use for hardware checks, how to pick the cheapest check, keeping
AGENTS.md itself up to date) doesn't count.

Not rules: general project description, build instructions that aren't asked
of PR authors, code style details enforced by a formatter (the "run the
formatter" instruction is the rule, not each style point), issue-reporting
advice, Code of Conduct content.

## Format

```json
{
  "repo": "kestra",
  "commit": "<pinned commit from manifest.tsv>",
  "requirements": [
    {
      "id": "kestra-01",
      "category": "target-branch",
      "strength": "must",
      "text": "Open PRs against the develop branch.",
      "evidence": [
        {"file": ".github/CONTRIBUTING.md", "line": 42, "quote": "exact text from that line"}
      ]
    }
  ]
}
```

- `line` is 1-based. `quote` is a verbatim substring of that line (so a test
  can check that the evidence still points at the right place).
- `strength` is `must` (required, PR gets closed or blocked otherwise) or
  `should` (asked for, but softer).
- If the same rule is stated in several files, list each place in `evidence`.
  It is still one rule.

## Categories

| category | meaning |
|---|---|
| `target-branch` | which branch the PR must target |
| `dco-signoff` | `Signed-off-by` / DCO on commits |
| `cla` | sign a CLA before the PR can be merged |
| `changeset` | add a changeset / changelog entry file |
| `commit-format` | commit message format (conventional commits, prefixes, length) |
| `commit-hygiene` | squash, rebase, no merge commits, one logical change per commit |
| `issue-first` | open or discuss an issue/discussion before the PR |
| `assignment` | wait to be assigned before working / opening a PR |
| `linked-issue` | reference the issue in the PR ("Fixes #123") |
| `ai-disclosure` | disclose AI use, or other AI-specific policy |
| `pr-template` | fill in the PR template or required description sections |
| `pr-scope` | keep PRs small / focused / one change |
| `tests-required` | add or update tests |
| `docs-required` | update docs when behaviour changes |
| `lint-format` | run a named lint or format command before submitting |
| `test-commands` | run a named test command before submitting |
| `ci-green` | CI must pass |
| `other` | anything else a PR author is told to do |

## Matching (used by the phase 1 scorer)

An extracted requirement matches a ground-truth rule when the category is the
same and one of its evidence locations is in the same file within 3 lines of
one of the rule's evidence locations. Each ground-truth rule can be matched
once.
