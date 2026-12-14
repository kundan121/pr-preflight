# Contributing rules found in angular

147 requirements from 24 files. Default branch: `main`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- the active RC branch. Patch bug fixes continue to merge into `main`, the active RC branch, and
  `target-branch-1` contributing-docs/branches-and-versioning.md:61
- Only issues with `cla:yes` should be merged into main.
  `target-branch-2` contributing-docs/triage-and-labelling.md:195

## cla (manual)

- Signing the CLA
  `cla-1` CONTRIBUTING.md:13
- Please sign our Contributor License Agreement (CLA) before sending PRs.
  `cla-2` CONTRIBUTING.md:99-101
- Please sign our Contributor License Agreement (CLA) before sending pull requests. For any code
  `cla-3` CONTRIBUTING.md:234-235
- For individuals, we have a [simple click-through form][individual-cla].
  `cla-4` CONTRIBUTING.md:237
- [print, sign and one of scan+email, fax or mail the form][corporate-cla].
  `cla-5` CONTRIBUTING.md:239
- If you have more than one GitHub account, or multiple email addresses associated with a single GitHub account, you must sign the CLA using the primary email address of the GitHub account used to autho...
  `cla-6` CONTRIBUTING.md:241
- [corporate-cla]: https://cla.developers.google.com/about/google-corporate
  `cla-7` CONTRIBUTING.md:251
- [individual-cla]: https://cla.developers.google.com/about/google-individual
  `cla-8` CONTRIBUTING.md:256
- Indicates whether a PR has a CLA on file for its author(s).
  `cla-9` contributing-docs/triage-and-labelling.md:194-195

## issue-first (manual)

- Before you submit an issue, please search the issue tracker. An issue for your problem might already exist and the discussion might inform you of workarounds readily available.
  `issue-first-1` CONTRIBUTING.md:56
- When in doubt, open an issue first before doing any sort of speculative implementation work
  `issue-first-2` CONTRIBUTING.md:81
- Untriaged issues can be found by selecting the issues with no milestone.
  `issue-first-3` contributing-docs/triage-and-labelling.md:31

## linked-issue (auto-checkable)

- Issue Number: N/A
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE.md:29

## commit-format (auto-checkable)

- The commit message follows our guidelines: https://github.com/angular/angular/blob/main/contributing-docs/commit-message-guidelines.md
  `commit-format-1` .github/PULL_REQUEST_TEMPLATE.md:5
- Commit Guidelines: format for commit messages and PR titles.
  `commit-format-2` AGENTS.md:16
- Commit Message Guidelines
  `commit-format-3` CONTRIBUTING.md:12
- Commit your changes using a descriptive commit message that follows our [commit message conventions][commit-message-guidelines].
  `commit-format-4` CONTRIBUTING.md:117
- Amend the last commit and modify the commit message:
  `commit-format-5` CONTRIBUTING.md:168
- If you need to update the commit message of an earlier commit, you can use `git rebase` in interactive mode.
  `commit-format-6` CONTRIBUTING.md:181
- We have very precise rules over how our Git commit messages must be formatted:
  `commit-format-7` CONTRIBUTING.md:224
- We have very precise rules over how our Git commit messages must be formatted.
  `commit-format-8` contributing-docs/commit-message-guidelines.md:3
- The `header` is mandatory and must conform to the Commit Message Header format.
  `commit-format-9` contributing-docs/commit-message-guidelines.md:16
- When the body is present it must be at least 20 characters long and must conform to the Commit Message Body format.
  `commit-format-10` contributing-docs/commit-message-guidelines.md:19
- The `footer` is optional. The Commit Message Footer format describes what the footer is used for and the structure it must have.
  `commit-format-11` contributing-docs/commit-message-guidelines.md:21
- The scope should be the name of the npm package affected (as perceived by the person reading the changelog generated from commit messages).
  `commit-format-12` contributing-docs/commit-message-guidelines.md:58
- Explain the motivation for the change in the commit message body. This commit message should explain _why_ you are making the change.
  `commit-format-13` contributing-docs/commit-message-guidelines.md:111
- The content of the commit message body should contain:
  `commit-format-14` contributing-docs/commit-message-guidelines.md:147
- a clear description of the reason for reverting the commit message.
  `commit-format-15` contributing-docs/commit-message-guidelines.md:150
- by the first line of the commit message of an earlier commit (it doesn't have to be the immediately
  `commit-format-16` contributing-docs/using-fixup-commits.md:17

## commit-hygiene (manual)

- fixup commits are squashed and rebased before merge, no need to do it manually.
  `commit-hygiene-1` AGENTS.md:41
- Create a fixup commit and push to your GitHub repository (this will update your Pull Request):
  `commit-hygiene-2` CONTRIBUTING.md:146
- If you need to update the commit message of an earlier commit, you can use `git rebase` in interactive mode.
  `commit-hygiene-3` CONTRIBUTING.md:181
- What are fixup commits
  `commit-hygiene-4` contributing-docs/using-fixup-commits.md:5-8
- commit right after the one you want to squash it into in the rebase TODO list and change the
  `commit-hygiene-5` contributing-docs/using-fixup-commits.md:90
- If you prefer to not have to pass the `--autosquash` option every time, you can change the default
  `commit-hygiene-6` contributing-docs/using-fixup-commits.md:104

## pr-template (auto-checkable)

- Fill in the PR template section: PR Checklist
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:1
- Fill in the PR template section: PR Type
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:9
- Fill in the PR template section: What is the current behavior?
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:25
- Fill in the PR template section: What is the new behavior?
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:31
- Fill in the PR template section: Does this PR introduce a breaking change?
  `pr-template-5` .github/PULL_REQUEST_TEMPLATE.md:33
- Fill in the PR template section: Other information
  `pr-template-6` .github/PULL_REQUEST_TEMPLATE.md:40
- Test components usually do not need selectors unless they are used in templates
  `pr-template-7` AGENTS.md:22
- Properties should have a concise description of what the property means:
  `pr-template-8` contributing-docs/coding-standards.md:126
- The `header` is mandatory and must conform to the Commit Message Header format.
  `pr-template-9` contributing-docs/commit-message-guidelines.md:16
- The `body` is mandatory for all commits except for those of type "docs".
  `pr-template-10` contributing-docs/commit-message-guidelines.md:18
- The `<type>` and ` ` fields are mandatory, the `(<scope>)` field is optional.
  `pr-template-11` contributing-docs/commit-message-guidelines.md:39
- Use the summary field to provide a succinct description of the change:
  `pr-template-12` contributing-docs/commit-message-guidelines.md:101
- Explain the motivation for the change in the commit message body. This commit message should explain _why_ you are making the change.
  `pr-template-13` contributing-docs/commit-message-guidelines.md:111
- Breaking Change section should start with the phrase `BREAKING CHANGE: ` followed by a _brief_ summary of the breaking change, a blank line, and a detailed description of the breaking change that also...
  `pr-template-14` contributing-docs/commit-message-guidelines.md:139
- Similarly, a Deprecation section should start with `DEPRECATED: ` followed by a short description of what is deprecated, a blank line, and a detailed description of the deprecation that also mentions...
  `pr-template-15` contributing-docs/commit-message-guidelines.md:141
- a clear description of the reason for reverting the commit message.
  `pr-template-16` contributing-docs/commit-message-guidelines.md:150
- for an issue. Each `area: ` label on GitHub should have a description of what it's for.
  `pr-template-17` contributing-docs/triage-and-labelling.md:14

## pr-scope (manual)

- Open the browser's DevTools to debug the tests (after, for example, having focused on specific
  `pr-scope-1` contributing-docs/building-with-bazel.md:132
- | Topic scope creep | Each topic should stay focused on one specific subject matter. Don't explain concepts that are better explained elsewhere, especially for web platform behaviors that are best exp...
  `pr-scope-2` contributing-docs/documentation-authoring.md:62

## tests-required (auto-checkable)

- Tests for the changes have been added (for bug fixes / features)
  `tests-required-1` .github/PULL_REQUEST_TEMPLATE.md:6

## test-commands (manual)

- Use `pnpm bazel test //target` to run tests.
  `test-commands-1` AGENTS.md:10
- Run the full Angular test suite, as described in the [developer documentation][dev-doc], and ensure that all tests pass.
  `test-commands-2` CONTRIBUTING.md:115
- Re-run the Angular test suites to ensure tests are still passing.
  `test-commands-3` CONTRIBUTING.md:144
- Update your local `main` with the latest upstream version:
  `test-commands-4` CONTRIBUTING.md:206
- Angular's main branch is `main`. This branch always represents the absolute latest changes. The
  `test-commands-5` contributing-docs/branches-and-versioning.md:20
- with `10.2.`. The version tagged on npm as `latest` will always correspond to such a branch,
  `test-commands-6` contributing-docs/branches-and-versioning.md:26
- run tests, and generate distributable files.
  `test-commands-7` contributing-docs/building-and-testing-angular.md:47
- Note that you should execute all test suites before submitting a PR to
  `test-commands-8` contributing-docs/building-and-testing-angular.md:124
- Test package in node: `pnpm test packages/core/test:test`
  `test-commands-9` contributing-docs/building-with-bazel.md:49-51
- `pnpm test //packages/core/...` for all tests, or
  `test-commands-10` contributing-docs/building-with-bazel.md:57-58
- Run test with `_debug` appended to the target name,
  `test-commands-11` contributing-docs/building-with-bazel.md:128
- `bazel run` only works in Bazel Windows with non-test targets. Ensure that you are using `bazel test` instead.
  `test-commands-12` contributing-docs/building-with-bazel.md:302

## lint-format (manual)

- Before submitting a PR or pushing a new commit, make sure the lint check `pnpm lint` passes.
  `lint-format-1` AGENTS.md:40
- Linting/verifying your Source Code
  `lint-format-2` contributing-docs/building-and-testing-angular.md:19

## other (manual)

- Please check if your PR fulfills the following requirements:
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:3
- Docs have been added / updated (for bug fixes / features)
  `other-2` .github/PULL_REQUEST_TEMPLATE.md:7
- Please check the one that applies to this PR using "x".
  `other-3` .github/PULL_REQUEST_TEMPLATE.md:13
- Other... Please describe:
  `other-4` .github/PULL_REQUEST_TEMPLATE.md:23
- Please describe the current behavior that you are modifying, or link to a relevant issue.
  `other-5` .github/PULL_REQUEST_TEMPLATE.md:27
- If this PR contains a breaking change, please describe the impact and migration path for existing applications below.
  `other-6` .github/PULL_REQUEST_TEMPLATE.md:38
- Create standalone component/directives by default, DO NOT introduce new NgModules/non-standalone components even if sibling tests use them.
  `other-7` AGENTS.md:20
- Do NOT use `fixture.detectChanges()` to manually trigger updates.
  `other-8` AGENTS.md:25-26
- Wait: `await fixture.whenStable()` to allow the framework to process the scheduled update.
  `other-9` AGENTS.md:28
- Use `useAutoTick()` (from `packages/private/testing/src/utils.ts`) to fast-forward time via the mock clock.
  `other-10` AGENTS.md:31
- Use the `waitFor` helper function exposed by `@angular/private/testing`
  `other-11` AGENTS.md:35
- Use the `gh` CLI (GitHub CLI) for creating and managing pull requests.
  `other-12` AGENTS.md:39
- For a Major Feature, first open an issue and outline your proposal so that it can be discussed.
  `other-13` CONTRIBUTING.md:45
- We want to fix all the issues as soon as possible, but before fixing a bug, we need to reproduce and confirm it.
  `other-14` CONTRIBUTING.md:58-59
- We require a minimal reproduction to save maintainers' time and ultimately be able to fix more bugs.
  `other-15` CONTRIBUTING.md:64
- We understand that sometimes it might be hard to extract essential bits of code from a larger codebase, but we really need to isolate the problem before we can fix it.
  `other-16` CONTRIBUTING.md:66
- Unfortunately, we are not able to investigate / fix bugs without a minimal reproduction, so if we don't hear back from you, we are going to close an issue that doesn't have enough info to be reproduce...
  `other-17` CONTRIBUTING.md:68
- We strongly value open source contribution and pull requests from community contributors. Please note that every pull request is reviewed and merged by an actual person on the team, which does take ti...
  `other-18` CONTRIBUTING.md:74
- You don't want to duplicate existing efforts.
  `other-19` CONTRIBUTING.md:77-78
- Discussing the design in an issue upfront helps to ensure that we're ready to accept your work. Pull requests are not the right place to do design work.
  `other-20` CONTRIBUTING.md:80
- Ideally the PR should be tied to an issue, but this is not required
  `other-21` CONTRIBUTING.md:83
- The change should improve code quality (i.e. addressing a TODO) or should impact / improve a feature
  `other-22` CONTRIBUTING.md:85
- Do not open pull requests that are addressing feature requests that are not labeled as "help wanted" as they usually need additional design work before we could accept pull requests
  `other-23` CONTRIBUTING.md:89
- The change should be well tested
  `other-24` CONTRIBUTING.md:91
- Before you submit your Pull Request (PR) consider the following guidelines:
  `other-25` CONTRIBUTING.md:97
- Fork the angular/angular repo.
  `other-26` CONTRIBUTING.md:103
- Create your patch, including appropriate test cases.
  `other-27` CONTRIBUTING.md:111
- Follow our Coding Rules.
  `other-28` CONTRIBUTING.md:113
- Push your branch to GitHub:
  `other-29` CONTRIBUTING.md:126
- Make the required updates to the code.
  `other-30` CONTRIBUTING.md:142
- Check out your branch:
  `other-31` CONTRIBUTING.md:162
- Push to your GitHub repository:
  `other-32` CONTRIBUTING.md:174
- Delete the remote branch on GitHub either through the GitHub web UI or your local shell as follows:
  `other-33` CONTRIBUTING.md:188
- Check out the main branch:
  `other-34` CONTRIBUTING.md:194
- Delete the local branch:
  `other-35` CONTRIBUTING.md:200
- All features or bug fixes must be tested by one or more specs (unit-tests).
  `other-36` CONTRIBUTING.md:216-218
- should specify `main`. However, some changes will explicitly use an earlier branch, such as
  `other-37` contributing-docs/branches-and-versioning.md:75
- | target: rc | A change that should be explicitly included in an active release candidate. |
  `other-38` contributing-docs/branches-and-versioning.md:88
- Every PR must have exactly one `target: *` label. Angular's dev tooling will merge the pull request
  `other-39` contributing-docs/branches-and-versioning.md:91
- Therefore PR authors and caretakers should consider publishing a new `-next` release after merging
  `other-40` contributing-docs/branches-and-versioning.md:100
- Two additional target labels do not map to specific versions while still defining which branch to merge into.
  `other-41` contributing-docs/branches-and-versioning.md:106
- Login to your GitHub account or create one by following the instructions given
  `other-42` contributing-docs/building-and-testing-angular.md:80
- Often for developers the best way to ensure the changes they have made work as expected is to run
  `other-43` contributing-docs/building-and-testing-angular.md:138-139
- A PR requires the `action: merge` and a `target: *` label to be merged.
  `other-44` contributing-docs/caretaking.md:13
- under `//packages/core/primitives` must be merged and synced into Google separately from other
  `other-45` contributing-docs/caretaking.md:27
- if a change is deemed risky or otherwise requires more thorough testing, add the `requires: TGP`
  `other-46` contributing-docs/caretaking.md:35
- tested. The `requires: TGP` label is automatically added to PRs that affect files
  `other-47` contributing-docs/caretaking.md:39
- Prefer `const` wherever possible, only using `let` when a value must change. Avoid `var` unless
  `other-48` contributing-docs/coding-standards.md:163
- Use PascalCase (aka UpperCamelCase).
  `other-49` contributing-docs/coding-standards.md:195-196
- use the imperative, present tense: "change" not "changed" nor "changes"
  `other-50` contributing-docs/commit-message-guidelines.md:103-105
- If the commit reverts a previous commit, it should begin with `revert: `, followed by the header of the reverted commit.
  `other-51` contributing-docs/commit-message-guidelines.md:145
- information about the SHA of the commit being reverted in the following format: `This reverts commit <SHA>`,
  `other-52` contributing-docs/commit-message-guidelines.md:149
- Use "Developer Preview" when:
  `other-53` contributing-docs/dev_preview_and_experimental.md:12
- The team has relatively high confidence the API will ship as stable.
  `other-54` contributing-docs/dev_preview_and_experimental.md:14-17
- The team has low-to-medium confidence that the API should exist at all.
  `other-55` contributing-docs/dev_preview_and_experimental.md:23-26
- All classes in Angular's public API are considered `final`. They should not be extended unless
  `other-56` contributing-docs/public-api-surface.md:55
- Note: An explicit benchmark target must be provided. You can use the prompt
  `other-57` contributing-docs/running-benchmarks.md:34
- Community contributors should limit themselves to no more than 3 open PRs at a
  `other-58` contributing-docs/spam.md:7
- PRs are merged or closed before opening more.
  `other-59` contributing-docs/spam.md:9
- If an issue or PR obviously relates to a release regression, the caretaker must assign an
  `other-60` contributing-docs/triage-and-labelling.md:33-34
- Initial triage should occur daily so that issues can move into detailed triage.
  `other-61` contributing-docs/triage-and-labelling.md:37
- PRs labels signal their state. Every triaged PR must have a `action: *` label assigned to it:
  `other-62` contributing-docs/triage-and-labelling.md:95
- `action: discuss`: Discussion is needed, to be led by the author.
  `other-63` contributing-docs/triage-and-labelling.md:97-100
- When a PR is ready for review, a review should be requested using the Reviewers interface in GitHub.
  `other-64` contributing-docs/triage-and-labelling.md:124
- The decision about the target must be done by the PR author and/or reviewer.
  `other-65` contributing-docs/triage-and-labelling.md:134
- `target: lts` PRs must target the specific LTS branch they would need to merge into in the GitHub
  `other-66` contributing-docs/triage-and-labelling.md:160
- cases which a change is desired in multiple LTS branches, individual PRs for each LTS branch must
  `other-67` contributing-docs/triage-and-labelling.md:162
- Before a PR can be merged it must be approved by the appropriate reviewer(s).
  `other-68` contributing-docs/triage-and-labelling.md:170
- To ensure that the right people review each change, we set review requests
  `other-69` contributing-docs/triage-and-labelling.md:172-173
- In any case, the reviewer should actually look through the code and provide feedback if necessary.
  `other-70` contributing-docs/triage-and-labelling.md:178
- There should always be a comment added to the PR to explain why the caretaker's assistance is
  `other-71` contributing-docs/triage-and-labelling.md:211
- The comment should be formatted like
  `other-72` contributing-docs/triage-and-labelling.md:213-214
- is failing due to external causes and the PR should still be merged.
  `other-73` contributing-docs/triage-and-labelling.md:217
- commit.
  `other-74` contributing-docs/using-fixup-commits.md:22
- Normally, these changes should be part of one of the original commits of the Pull Request.
  `other-75` contributing-docs/using-fixup-commits.md:49
- to see what are the new changes that need to be reviewed and verify that their earlier feedback has
  `other-76` contributing-docs/using-fixup-commits.md:55
