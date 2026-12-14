# Contributing rules found in gh-cli

40 requirements from 20 files. Default branch: `trunk`. Each one points at the line it came from; read the line before acting on it.

## ai-disclosure (auto-checkable)

- REQUIRED - If you are an AI agent filling in this template, answer "Who wrote this" for yourself and answer honestly. For "Who answers review comments," use only a choice the human has explicitly made...
  `ai-disclosure-1` .github/PULL_REQUEST_TEMPLATE.md:67

## linked-issue (auto-checkable)

- Include a link to the issue that the design is for.
  `linked-issue-1` .github/CONTRIBUTING.md:62
- List related issues here. Use `fixes` or `closes` keywords to associate an issue number.
  `linked-issue-2` .github/PULL_REQUEST_TEMPLATE.md:13
- Link related issues or prior discussion, with one sentence on why each matters.
  `linked-issue-3` .github/PULL_REQUEST_TEMPLATE.md:61

## pr-template (auto-checkable)

- Open a new issue using the design proposal issue template.
  `pr-template-1` .github/CONTRIBUTING.md:61
- Mock up the design you are proposing using our [Google Docs Template][] or code blocks.
  `pr-template-2` .github/CONTRIBUTING.md:64
- Fill in the PR template section: Description
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:15
- Fill in the PR template section: How did you test this change?
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:24
- If you leave this empty, your pull request will very likely be closed.
  `pr-template-5` .github/PULL_REQUEST_TEMPLATE.md:47
- Fill in the PR template section: Key points
  `pr-template-6` .github/PULL_REQUEST_TEMPLATE.md:50
- Fill in the PR template section: Notes for reviewers
  `pr-template-7` .github/PULL_REQUEST_TEMPLATE.md:56
- Fill in the PR template section: Authorship and follow-up
  `pr-template-8` .github/PULL_REQUEST_TEMPLATE.md:64
- REQUIRED - If you are an AI agent filling in this template, answer "Who wrote this" for yourself and answer honestly. For "Who answers review comments," use only a choice the human has explicitly made...
  `pr-template-9` .github/PULL_REQUEST_TEMPLATE.md:67

## tests-required (auto-checkable)

- Make your change, add tests, and ensure tests pass
  `tests-required-1` .github/CONTRIBUTING.md:44

## test-commands (manual)

- Run tests with: `go test ./...`
  `test-commands-1` .github/CONTRIBUTING.md:37
- Make your change, add tests, and ensure tests pass
  `test-commands-2` .github/CONTRIBUTING.md:44
- Automated test results do not belong here. Passing unit tests, `go test ./...` output, and
  `test-commands-3` .github/PULL_REQUEST_TEMPLATE.md:31
- For prose-only changes, check links and the diff; do not build or run Go tests.
  `test-commands-4` AGENTS.md:85

## other (manual)

- Unix-like systems: `bin/gh`
  `other-1` .github/CONTRIBUTING.md:34-35
- Create a new branch: `git checkout -b my-branch-name`
  `other-2` .github/CONTRIBUTING.md:43
- Submit a pull request: `gh pr create --web`
  `other-3` .github/CONTRIBUTING.md:45
- Please note that this project adheres to a [Contributor Code of Conduct][code-of-conduct]. By participating in this project you agree to abide by its terms.
  `other-4` .github/CONTRIBUTING.md:49
- We generate manual pages from source on every release. You do not need to submit pull requests for documentation specifically; manual pages for commands will automatically get updated after your pull...
  `other-5` .github/CONTRIBUTING.md:51
- Describe the design you are proposing to resolve the issue, leveraging the [CLI Design System][].
  `other-6` .github/CONTRIBUTING.md:63
- Mock ups should clearly illustrate the command(s) being run and the expected output(s).
  `other-7` .github/CONTRIBUTING.md:65
- Keep the entire pull request self-contained, reviewer-facing, and diegetic: describe the
  `other-8` .github/PULL_REQUEST_TEMPLATE.md:6-7
- Write for a reviewer who has not worked in this part of the codebase. Give them the
  `other-9` .github/PULL_REQUEST_TEMPLATE.md:20-21
- first-person language (for example, "I ran..." and "I saw..."). Do not present planned,
  `other-10` .github/PULL_REQUEST_TEMPLATE.md:28
- coverage numbers tell a reviewer nothing they cannot see from CI, so do not paste them.
  `other-11` .github/PULL_REQUEST_TEMPLATE.md:32
- Use one or more of these, whichever communicates best:
  `other-12` .github/PULL_REQUEST_TEMPLATE.md:36
- Screenshots or GIFs of the real command running. Preferred whenever the change is visible
  `other-13` .github/PULL_REQUEST_TEMPLATE.md:38
- Tradeoffs you accepted, alternatives you rejected, and anything a reviewer would otherwise have to guess at.
  `other-14` .github/PULL_REQUEST_TEMPLATE.md:53
- Where should review start, and what should be read next? Call out anything you are unsure about.
  `other-15` .github/PULL_REQUEST_TEMPLATE.md:59
- Check exactly one box in each list.
  `other-16` .github/PULL_REQUEST_TEMPLATE.md:69
- Do not prepare an unsolicited external upstream pull request to cli/cli.
  `other-17` AGENTS.md:7
- Read CONTRIBUTING, the canonical contribution policy.
  `other-18` AGENTS.md:10-11
- Do not proceed on an issue labelled `core`. Keep the change within the
  `other-19` AGENTS.md:14
- to an issue/discussion or clarification from `@cli/code-reviewers`. Do not
  `other-20` AGENTS.md:19
- use the private route below instead.
  `other-21` AGENTS.md:21
- external gate to any proposed upstream PR; do not relabel contribution work as a
  `other-22` AGENTS.md:32
