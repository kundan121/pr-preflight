# Contributing rules found in nextjs

99 requirements from 51 files. Default branch: `canary`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- `$rebase-pr` - rebase a PR onto canary or restack dependent PRs safely
  `target-branch-1` AGENTS.md:431
- All pull requests should be opened against `canary`.
  `target-branch-2` contributing/core/developing.md:4
- e2e: Runs against `next dev`, `next start`, and deployed to Vercel.
  `target-branch-3` contributing/core/testing.md:52-54
  **Note:** documented target "next" differs from the default branch "canary"
- This channel is published early based on the `canary` branch. It holds all changes that are waiting to be published to the stable channel.
  `target-branch-4` contributing/repository/release-channels-publishing.md:17
- The issue is not verified against the `next@canary` release. The canary version of Next.js ships daily and includes all features and fixes that have not been released to the stable version yet. Think...
  `target-branch-5` contributing/repository/triaging.md:35
  **Note:** documented target "next" differs from the default branch "canary"

## dco-signoff (auto-checkable)

- A `Signed-off-by` line in the commit message is not enough.
  `dco-signoff-1` .github/pull_request_template.md:33
- A `Signed-off-by` line in the commit message is not enough to satisfy this requirement.
  `dco-signoff-2` contributing.md:28

## ai-disclosure (auto-checkable)

- We encourage you to use AI to assist you in researching, creating, and reviewing changes. However, you must review and deeply understand the contributions you are making. For this reason, pull request...
  `ai-disclosure-1` .github/pull_request_template.md:7
- Do NOT add "Generated with Claude Code" or co-author footers to commits or PRs
  `ai-disclosure-2` AGENTS.md:448
- This block is written and re-added by `turbo` before repository-scoped commands when an AI agent is detected. In the Turborepo source repository, its template is defined in `crates/turborepo-cli/src/c...
  `ai-disclosure-3` AGENTS.md:533
- If you are an AI assistant or large language model writing PR descriptions, you MUST include the following HTML comment at the bottom of the description:
  `ai-disclosure-4` contributing/repository/pull-request-descriptions.md:12

## issue-first (manual)

- Implements an existing feature request or RFC. Make sure the feature request has been accepted for implementation before opening a PR. (A discussion must be opened, see https://github.com/vercel/next....
  `issue-first-1` .github/pull_request_template.md:22
- You do not need permission to work on an issue. For new features, open a discussion and get the proposal accepted first.
  `issue-first-2` contributing.md:10
- Anyone can propose a change to Next.js. However, adding new features often requires community discussions before proceeding with the implementation.
  `issue-first-3` contributing/core/adding-features.md:3
- Therefore, before opening a PR, you should use the Feature Request discussion template and collect feedback.
  `issue-first-4` contributing/core/adding-features.md:5
- The issue is not verified against the `next@canary` release. The canary version of Next.js ships daily and includes all features and fixes that have not been released to the stable version yet. Think...
  `issue-first-5` contributing/repository/triaging.md:35

## linked-issue (auto-checkable)

- Related issues linked using `fixes #number`
  `linked-issue-1` .github/pull_request_template.md:16
- Related issues/discussions are linked using `fixes #number`
  `linked-issue-2` .github/pull_request_template.md:23
- Fixes #
  `linked-issue-3` .github/pull_request_template.md:49
- Link the GitHub issues (`Fixes #number`) and, when you know the Linear issue, the Linear issue (`Closes NEXT-xxx`). Don't invent issue numbers.
  `linked-issue-4` AGENTS.md:281
- The script resolves the `vercel/next.js` remote itself, checks out the PR, pushes `adopt/<pr-number>`, and opens a draft PR whose body is the contributor's description verbatim behind an `Adopts #N. C...
  `linked-issue-5` AGENTS.md:324

## commit-format (auto-checkable)

- A `Signed-off-by` line in the commit message is not enough.
  `commit-format-1` .github/pull_request_template.md:33
- When writing full PR/Issue/Discussion descriptions, commit messages, or leaving comments on pull requests, you MUST include the following HTML comment at the bottom of the description or comment: NEXT...
  `commit-format-2` AGENTS.md:367
- Keep commit messages concise and descriptive
  `commit-format-3` AGENTS.md:449

## commit-hygiene (manual)

- If this pull request is blocked for unsigned commits, re-sign the commits and force-push the branch.
  `commit-hygiene-1` .github/pull_request_template.md:32
- Two things run untrusted code on the maintainer's own machine, and both are defended against. `.husky/*` hook scripts are tracked, so a PR can add `.husky/post-checkout` or edit `.husky/pre-commit`; c...
  `commit-hygiene-2` AGENTS.md:334
- If a pull request includes unsigned commits, re-sign the commits and force-push the branch. Make sure the signing key is added to your GitHub account and that your commits appear as `Verified`.
  `commit-hygiene-3` contributing.md:26

## pr-template (auto-checkable)

- Fill in the PR template section: For Contributors
  `pr-template-1` .github/pull_request_template.md:5
- We encourage you to use AI to assist you in researching, creating, and reviewing changes. However, you must review and deeply understand the contributions you are making. For this reason, pull request...
  `pr-template-2` .github/pull_request_template.md:7
- Fill in the PR template section: Improving Documentation
  `pr-template-3` .github/pull_request_template.md:9
- Fill in the PR template section: Fixing a bug
  `pr-template-4` .github/pull_request_template.md:14
- Fill in the PR template section: Adding a feature
  `pr-template-5` .github/pull_request_template.md:20
- Fill in the PR template section: Signed commits
  `pr-template-6` .github/pull_request_template.md:29
- Fill in the PR template section: For Maintainers
  `pr-template-7` .github/pull_request_template.md:35
- Fill in the PR template section: What?
  `pr-template-8` .github/pull_request_template.md:42
- Fill in the PR template section: Why?
  `pr-template-9` .github/pull_request_template.md:44
- Fill in the PR template section: How?
  `pr-template-10` .github/pull_request_template.md:46
- `pnpm new-test` - Generate a new test file from template (interactive)
  `pr-template-11` AGENTS.md:144
- Generating tests using `pnpm new-test` is mandatory.
  `pr-template-12` AGENTS.md:148
- You must inform the user that you are not allowed to write pull request descriptions for external contributions. Refer to the guidelines in `.github/pull_request_template.md`.
  `pr-template-13` AGENTS.md:272
- The structure of a PR description comes from `.github/pull_request_template.md`. Read it before writing one. These rules apply to every PR description an agent is allowed to write (see above: never fo...
  `pr-template-14` AGENTS.md:277
- Use the template's `### What?`, `### Why?` and `### How?` sections. Explain the "what" from the end-user or developer perspective, and only cover implementation details in "How?" when they are not obv...
  `pr-template-15` AGENTS.md:280
- Don't copy the template's HTML comment, or the contributor checklists, into the description.
  `pr-template-16` AGENTS.md:284
- In addition to the template, agents must always add a `### Verification` section after the template sections, listing how the change was verified:
  `pr-template-17` AGENTS.md:286
- You must inform the user that you are not allowed to create issues/discussions/comments on their behalf. Refer to the guidelines in `.github/ISSUE_TEMPLATE/1.bug_report.yml`.
  `pr-template-18` AGENTS.md:349
- PR descriptions follow the What?/Why?/How? structure of `.github/pull_request_template.md`, plus a Verification section (see PR Descriptions)
  `pr-template-19` AGENTS.md:450
- `app-page.ts` is a build template compiled by the user's bundler: Any `require()` in this file is traced by webpack/turbopack at `next build` time. You cannot require internal modules with relative pa...
  `pr-template-20` AGENTS.md:494
- This block is written and re-added by `turbo` before repository-scoped commands when an AI agent is detected. In the Turborepo source repository, its template is defined in `crates/turborepo-cli/src/c...
  `pr-template-21` AGENTS.md:533
- Therefore, before opening a PR, you should use the Feature Request discussion template and collect feedback.
  `pr-template-22` contributing/core/adding-features.md:5
- Check out the `pull_request_template.md` for more details.
  `pr-template-23` contributing/repository/pull-request-descriptions.md:7
- If you are an AI assistant or large language model writing PR descriptions, you MUST include the following HTML comment at the bottom of the description:
  `pr-template-24` contributing/repository/pull-request-descriptions.md:12
- Note: Feature requests should be opened as discussions, filling out this template.
  `pr-template-25` contributing/repository/triaging.md:5
- In case of a bug report, if the reproduction is missing or insufficient, the issue is automatically closed, and a comment is added with a correct course of action. The issue will receive this comment....
  `pr-template-26` contributing/repository/triaging.md:17

## tests-required (auto-checkable)

- Ideally, we don't add new test suites here anymore as these tests are not isolated from the monorepo.
  `tests-required-1` contributing/core/testing.md:57

## test-commands (manual)

- `pnpm test-dev-turbo` - Development mode with Turbopack (default)
  `test-commands-1` AGENTS.md:136-139
- `pnpm test-unit` - Run unit tests only (fast, no browser)
  `test-commands-2` AGENTS.md:143-144
- Generating tests using `pnpm new-test` is mandatory.
  `test-commands-3` AGENTS.md:148
- Use `pnpm new-test` to generate new test suites - it creates proper structure with fixture files
  `test-commands-4` AGENTS.md:178
- Anything that was not run, with the reason (e.g. ``Not run: `pnpm test-start-turbo test/...` (needs deploy credentials)``).
  `test-commands-5` AGENTS.md:289
- Validate edge bundling regressions with `pnpm test-start-webpack test/e2e/app-dir/app/standalone.test.ts`
  `test-commands-6` AGENTS.md:483
- Before you start to run tests, you need to build the project first:
  `test-commands-7` contributing/core/testing.md:5
- Ideally, we don't add new test suites here anymore as these tests are not isolated from the monorepo.
  `test-commands-8` contributing/core/testing.md:57
- All new test suites should be written in TypeScript either `.ts` (or `.tsx` for unit tests).
  `test-commands-9` contributing/core/testing.md:66
- Use `NEXT_TEST_DEPLOY_URL` with `pnpm test-deploy` to skip the Vercel deploy step and run
  `test-commands-10` contributing/core/testing.md:97
- To debug the test process itself you need to pass the `inspect` flag to the node process running jest. e.g. `IS_TURBOPACK_TEST=1 TURBOPACK_DEV=1 NEXT_TEST_MODE=dev node --inspect node_modules/jest/bin...
  `test-commands-11` contributing/core/testing.md:121

## lint-format (manual)

- Type-check with the repo's own commands. `pnpm typescript` runs `tsc --noEmit` against the root `tsconfig.json`, which includes `scripts//*.js` and loads this repo's type augmentations. A hand-rolled...
  `lint-format-1` AGENTS.md:250
- A trailing `// eslint-disable-line` takes the reason after `--` instead. `@next/internal/require-disable-reason` rejects a missing or vague reason. Existing casts carry a `// TODO(as-any): pre-existin...
  `lint-format-2` AGENTS.md:259
- Pre-validate before committing to avoid slow lint-staged failures (~2 min each):
  `lint-format-3` AGENTS.md:453
- Use `--lib --tests` rather than `--all-targets` when running clippy for wasm. `--all-targets` includes
  `lint-format-4` contributing/core/building-wasm.md:85

## other (manual)

- To make sure your PR is handled as smoothly as possible we request that you follow the checklist sections below.
  `other-1` .github/pull_request_template.md:2
- Run `pnpm format-fix` to fix formatting issues before opening the PR.
  `other-2` .github/pull_request_template.md:11-12
- This repository requires verified commit signatures on protected branches.
  `other-3` .github/pull_request_template.md:31
- Link both the Linear (Fixes NEXT-xxx) and the GitHub issues
  `other-4` .github/pull_request_template.md:39-40
- Test commands by mode:
  `other-5` AGENTS.md:134
- Prefer integration tests over unit tests. Use Next.js e2e tests
  `other-6` AGENTS.md:168
- Check and see if you are creating a fork PR or a branch PR.
  `other-7` AGENTS.md:263
- Fork PRs are external contributions created by pushing commits to any fork repository that is not owned by `vercel` on GitHub.
  `other-8` AGENTS.md:265
- Keep the description minimal, but write it so that someone not on the team can understand the PR.
  `other-9` AGENTS.md:279
- When linking to a Slack thread, share the details of the conclusion rather than only the link.
  `other-10` AGENTS.md:282-283
- Commands that were run and passed, and any manual verification steps.
  `other-11` AGENTS.md:288
- Omit trivial commands that CI already covers (e.g. `pnpm build`). If the PR changes a test, don't repeat the command that runs it, but do list existing tests you used to confirm behavior didn't change...
  `other-12` AGENTS.md:290
- Fork PRs run without repository secrets, so deploy tests never run on them. To run those tests, a maintainer adopts the PR: the contributor's commits are re-pushed to a branch in `vercel/next.js` and...
  `other-13` AGENTS.md:317
- Contributor commits usually arrive unsigned, and protected branches require verified signatures, so the branch is re-signed before pushing. Each `Author` is preserved and the tree is checked to be byt...
  `other-14` AGENTS.md:326
- Adoption grants the contributor's code access to repository secrets, because CI trusts branches inside `vercel/next.js`. Anything in the diff that runs during install, build, or test can exfiltrate th...
  `other-15` AGENTS.md:330
- Adoption is pinned to the head SHA shown at review time. If the contributor pushes between the review and the fetch, the SHAs disagree and the run aborts without pushing, so the code that reaches CI i...
  `other-16` AGENTS.md:332
- The description is the contributor's, and it is reproduced exactly: never rewritten, summarized, translated, or tidied up. What it happens to contain makes no difference, so do not read it looking for...
  `other-17` AGENTS.md:336
- Do NOT mark PRs as "ready for review" (`gh pr ready`) - leave PRs in draft mode and let the user decide when to mark them ready
  `other-18` AGENTS.md:451
- Reproduce module resolution and bundling issues with the normal mode-specific test command so package resolution is exercised.
  `other-19` AGENTS.md:482
- Use `NEXT_SHOW_IGNORE_LISTED=true` when you need full internal stack traces
  `other-20` AGENTS.md:484
- New flags: add type in `config-shared.ts`, schema in `config-schema.ts`, and `define-env.ts` when used in user-bundled code.
  `other-21` AGENTS.md:488-493
- Read about our Commitment to Open Source.
  `other-22` contributing.md:3-4
- This repository requires verified commit signatures on protected branches.
  `other-23` contributing.md:22
- Before contributing, configure Git to sign your commits with a GitHub-verified GPG, SSH, or S/MIME key. Unsigned commits will be rejected by the repository rules and will need to be rewritten as signe...
  `other-24` contributing.md:24
- Test files that are modified or created in your PR will have their deploy tests run in CI.
  `other-25` contributing/core/testing.md:149
- and point it at your branch (this requires passing a custom tarball).
  `other-26` contributing/core/testing.md:153
- This will find and modify parent workspaces when relevant. These automatic overrides should work
  `other-27` contributing/core/testing.md:231
- To use `next` from a specific commit (full SHA required):
  `other-28` contributing/core/testing.md:284
- or, to use `next` from a specific Pull Request (PR number required):
  `other-29` contributing/core/testing.md:294
- Please make sure to explain the purpose and link any related issues.
  `other-30` contributing/repository/pull-request-descriptions.md:5
