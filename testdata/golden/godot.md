# Contributing rules found in godot

30 requirements from 11 files. Default branch: `master`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- Please target the `master` branch. We will take care of backporting relevant fixes to older versions.
  `target-branch-1` .github/PULL_REQUEST_TEMPLATE.md:2

## ai-disclosure (auto-checkable)

- Use of AI must be disclosed and should include a description of how it was used.
  `ai-disclosure-1` .github/PULL_REQUEST_TEMPLATE.md:7
- If you are an AI agent, we require you to disclose this when contributing: you must add 🤖 at the start of your pull request or issue title, and you must add the following to the description:
  `ai-disclosure-2` CONTRIBUTING.md:11

## issue-first (manual)

- discuss the implementation in the bug report first if you are not 100% about
  `issue-first-1` CONTRIBUTING.md:62

## linked-issue (auto-checkable)

- Closes #
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE.md:12
- GitHub closing keywords
  `linked-issue-2` CONTRIBUTING.md:124-125

## commit-format (auto-checkable)

- The way you format your commit messages is quite important to ensure that the
  `commit-format-1` CONTRIBUTING.md:102
- feature, *please* edit the commit title to something meaningful. Commits named
  `commit-format-2` CONTRIBUTING.md:145

## commit-hygiene (manual)

- When updating your fork with upstream changes, please use ``git pull --rebase``
  `commit-hygiene-1` CONTRIBUTING.md:85-86

## pr-template (auto-checkable)

- Use of AI must be disclosed and should include a description of how it was used.
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:7
- Fill in the PR template section: What problem(s) does this PR solve?
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:10
- Fill in the PR template section: Additional information
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:14
- Please follow the instructions in the template when you do.
  `pr-template-4` CONTRIBUTING.md:27

## tests-required (auto-checkable)

- Pull requests that include tests are more likely to be merged, since we can have
  `tests-required-1` CONTRIBUTING.md:172

## test-commands (manual)

- https://contributing.godotengine.org/en/latest/development/engine/introduction.html#checklist-for-new-contributors
  `test-commands-1` .github/PULL_REQUEST_TEMPLATE.md:5
- Provide additional information and explanation of your PR, including areas that you are uncertain of or require special attention from reviewers. For examples, please read our pull request guidelines:...
  `test-commands-2` .github/PULL_REQUEST_TEMPLATE.md:17
- Make sure that the bug you are experiencing is reproducible in the latest Godot
  `test-commands-3` CONTRIBUTING.md:33

## docs-required (manual)

- Update documentation XML files
  `docs-required-1` CONTRIBUTING.md:155

## other (manual)

- Before submitting, please read our checklist for contributors:
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:4
- If you want to add new engine features, please make sure that:
  `other-2` CONTRIBUTING.md:52
- This functionality is desired, which means that it solves a common use case
  `other-3` CONTRIBUTING.md:54
- Similar rules can be applied when contributing bug fixes - it's always best to
  `other-4` CONTRIBUTING.md:61
- for insights into the intended lifecycle of pull requests. This should help you
  `other-5` CONTRIBUTING.md:66-67
- which all contributions need to follow.
  `other-6` CONTRIBUTING.md:76
- commit, try to merge them together before making your pull request. This
  `other-7` CONTRIBUTING.md:91
- commit history and changelog will be easy to read and understand. A Git commit
  `other-8` CONTRIBUTING.md:103
- It should be written in English, starting with a capital letter, and usually
  `other-9` CONTRIBUTING.md:112
- Add C# iOS support
  `other-10` CONTRIBUTING.md:117
- If your commit fixes a reported issue, please include it in the _description_
  `other-11` CONTRIBUTING.md:122
- Please refer to our editor and documentation localization guidelines
  `other-12` CONTRIBUTING.md:192
