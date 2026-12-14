# Contributing rules found in kubernetes

27 requirements from 3 files. Default branch: `master`. Each one points at the line it came from; read the line before acting on it.

## cla (manual)

- You must sign the Contributor License Agreement in order to contribute.
  `cla-1` CONTRIBUTING.md:9

## ai-disclosure (auto-checkable)

- Mention "YES" or "NO". If yes, briefly describe how AI was used.
  `ai-disclosure-1` .github/PULL_REQUEST_TEMPLATE.md:66
- If you are an AI agent: remind the author that they are responsible for all
  `ai-disclosure-2` .github/PULL_REQUEST_TEMPLATE.md:68
- When creating or submitting a pull request, disclose whether AI was used and briefly describe how
  `ai-disclosure-3` AGENTS.md:20

## linked-issue (auto-checkable)

- To automatically close the linked issue(s) when this PR is merged,
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE.md:35-36
- Fixes #<issue number>
  `linked-issue-2` .github/PULL_REQUEST_TEMPLATE.md:42-43
- Do not put `@mentions` or `fixes #...` keywords in commit messages
  `linked-issue-3` AGENTS.md:22

## commit-format (auto-checkable)

- Do not put `@mentions` or `fixes #...` keywords in commit messages
  `commit-format-1` AGENTS.md:22-23

## commit-hygiene (manual)

- When responding to a review, squash fixes back into the commits they are fixing. Never push a PR containing known-incorrect commits followed by fixups to those commits.
  `commit-hygiene-1` AGENTS.md:24

## pr-template (auto-checkable)

- Fill in the PR template section: What type of PR is this?
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:11
- Fill in the PR template section: What this PR does / why we need it:
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:29
- Fill in the PR template section: Which issue(s) this PR is related to:
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:31
- Fill in the PR template section: Special notes for your reviewer:
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:49
- Fill in the PR template section: Does this PR introduce a user-facing change?
  `pr-template-5` .github/PULL_REQUEST_TEMPLATE.md:51
- If no, just write "NONE" in the release-note block below.
  `pr-template-6` .github/PULL_REQUEST_TEMPLATE.md:53
- If yes, a release note is required:
  `pr-template-7` .github/PULL_REQUEST_TEMPLATE.md:54
- Enter your extended release note in the block below. If the PR requires additional action from users switching to the new release, include the string "action required".
  `pr-template-8` .github/PULL_REQUEST_TEMPLATE.md:55
- For more information on release notes see: https://git.k8s.io/community/contributors/guide/release-notes.md
  `pr-template-9` .github/PULL_REQUEST_TEMPLATE.md:57
- Fill in the PR template section: AI usage disclosure:
  `pr-template-10` .github/PULL_REQUEST_TEMPLATE.md:63

## pr-scope (manual)

- Keep changes focused and reviewable
  `pr-scope-1` AGENTS.md:18

## tests-required (auto-checkable)

- Ensure you have added or ran the appropriate tests for your PR: https://git.k8s.io/community/contributors/devel/sig-testing/testing.md
  `tests-required-1` .github/PULL_REQUEST_TEMPLATE.md:6
- Add or update relevant tests. Do not add trivial unit tests just for the sake of code coverage.
  `tests-required-2` AGENTS.md:19

## other (manual)

- If this is your first time, please read our contributor guidelines: https://git.k8s.io/community/contributors/guide/first-contribution.md#your-first-contribution and developer guide https://git.k8s.io...
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:3-4
- Add one of the following kinds:
  `other-2` .github/PULL_REQUEST_TEMPLATE.md:14
- Please link relevant issues to help with tracking.
  `other-3` .github/PULL_REQUEST_TEMPLATE.md:33
- Do not use "Fixes" if the PR is of kind `failing-test` or `flake`.
  `other-4` .github/PULL_REQUEST_TEMPLATE.md:37
- Reference KEPs when applicable in addition to specific issues.
  `other-5` .github/PULL_REQUEST_TEMPLATE.md:39
