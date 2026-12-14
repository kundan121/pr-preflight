# Contributing rules found in docker-cli

48 requirements from 14 files. Default branch: `master`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- Pull requests must be cleanly rebased on top of master without multiple branches
  `target-branch-1` CONTRIBUTING.md:181

## dco-signoff (auto-checkable)

- Make sure commits are signed off (`git commit -s`) with your real name.
  `dco-signoff-1` .github/PULL_REQUEST_TEMPLATE.md:5
- The sign-off is a simple line at the end of the explanation for the patch. Your
  `dco-signoff-2` CONTRIBUTING.md:223
- Signed-off-by: Joe Smith <joe.smith@email.com>
  `dco-signoff-3` CONTRIBUTING.md:268
- commit automatically with `git commit -s`.
  `dco-signoff-4` CONTRIBUTING.md:273

## issue-first (manual)

- doesn't already include that problem or suggestion before submitting an issue.
  `issue-first-1` CONTRIBUTING.md:37
- If it's a feature branch, create an enhancement issue to announce
  `issue-first-2` CONTRIBUTING.md:115

## linked-issue (auto-checkable)

- If the PR relates to an existing issue or PR, mention it at the top:
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE.md:7
- Include an issue reference like `Closes #XXXX` or `Fixes #XXXX` in the pull request
  `linked-issue-2` CONTRIBUTING.md:200

## commit-format (auto-checkable)

- Commit messages must be written in the imperative mood (max. 72 chars), followed
  `commit-format-1` CONTRIBUTING.md:136

## commit-hygiene (manual)

- Pull requests must be cleanly rebased on top of master without multiple branches
  `commit-hygiene-1` CONTRIBUTING.md:181
- Before you make a pull request, squash your commits into logical units of work
  `commit-hygiene-2` CONTRIBUTING.md:187
- high majority of submissions should have a single commit, so if in doubt: squash
  `commit-hygiene-3` CONTRIBUTING.md:193

## pr-template (auto-checkable)

- Fill in the PR template section: Summary
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:15
- Fill in the PR template section: Release notes (optional)
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:17
- One-sentence user-facing release note.
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:20
- Fill in the PR template section: A picture of a cute animal (not mandatory but encouraged)
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:37
- Pull request descriptions should be as clear as possible and include a reference
  `pr-template-5` CONTRIBUTING.md:133

## pr-scope (manual)

- guidelines. We are not looking for a massive PR that fixes this, since that
  `pr-scope-1` CONTRIBUTING.md:358

## tests-required (auto-checkable)

- Submit unit tests for your changes. Go has a great test framework built in; use
  `tests-required-1` CONTRIBUTING.md:119

## test-commands (manual)

- After every commit, make sure the test suite passes. Include documentation
  `test-commands-1` CONTRIBUTING.md:196
- All tests should run with `go test` and outside tooling should not be
  `test-commands-2` CONTRIBUTING.md:386

## lint-format (manual)

- and maintenance. Always run `gofmt -s -w file.go` on each changed file before
  `lint-format-1` CONTRIBUTING.md:130
- All code should be formatted with `gofumpt` (preferred) or `gofmt -s`.
  `lint-format-2` CONTRIBUTING.md:367

## docs-required (manual)

- Update the documentation when creating or modifying features. Test your
  `docs-required-1` CONTRIBUTING.md:124
- After every commit, make sure the test suite passes. Include documentation
  `docs-required-2` CONTRIBUTING.md:196

## other (manual)

- Please make sure you've read and understood our contributing guidelines;
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:2
- Follow up to: https://github.com/docker/cli/pull/12345678
  `other-2` .github/PULL_REQUEST_TEMPLATE.md:11
- Use present tense and imperative tone.
  `other-3` .github/PULL_REQUEST_TEMPLATE.md:22
- Don't print warnings in `docker info` for broken symlinks in CLI plugin directories.
  `other-4` .github/PULL_REQUEST_TEMPLATE.md:26
- guidelines useful to experienced open source contributors. Finally, make sure
  `other-5` CONTRIBUTING.md:4
- The output of `docker version`.
  `other-6` CONTRIBUTING.md:46-47
- it? Do it! We will appreciate it. Any significant improvement should be
  `other-7` CONTRIBUTING.md:62
- We are always thrilled to receive pull requests. We do our best to process them
  `other-8` CONTRIBUTING.md:66-69
- Fork the repository and make changes on your fork in a feature branch:
  `other-9` CONTRIBUTING.md:111
- If it's a bug fix branch, name it XXXX-something where XXXX is the number of
  `other-10` CONTRIBUTING.md:113
- Write clean code. Universally formatted code promotes ease of writing, reading,
  `other-11` CONTRIBUTING.md:129
- why the work is necessary. The explanatory text should be separated by an
  `other-12` CONTRIBUTING.md:138
- set of patches that should be reviewed together: for example, upgrading the
  `other-13` CONTRIBUTING.md:189
- Do not add yourself to the `AUTHORS` file, as it is regenerated regularly
  `other-14` CONTRIBUTING.md:204
- A change requires LGTMs from an absolute majority of the maintainers of each
  `other-15` CONTRIBUTING.md:214
- Use a known identity (sorry, no anonymous contributions.)
  `other-16` CONTRIBUTING.md:270
- Keep it legal: Basically, don't get us in trouble. Share only content that
  `other-17` CONTRIBUTING.md:301-302
- Stay on topic: Make sure that you are posting to the correct channel and
  `other-18` CONTRIBUTING.md:305-306
- Don't send email to the maintainers: There's no need to send email to the
  `other-19` CONTRIBUTING.md:310
- pull request. Instead of sending an email, GitHub mentions should be
  `other-20` CONTRIBUTING.md:312
- Third occurrence: Depending on the violation, we may need to delete or ban
  `other-21` CONTRIBUTING.md:327
- Obvious spammers are banned on first occurrence. If we don't do this, we'll
  `other-22` CONTRIBUTING.md:332
