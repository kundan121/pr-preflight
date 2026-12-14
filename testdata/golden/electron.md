# Contributing rules found in electron

35 requirements from 65 files. Default branch: `main`. Each one points at the line it came from; read the line before acting on it.

## ai-disclosure (auto-checkable)

- Using a coding agent / AI? Read the policy: https://github.com/electron/governance/blob/main/policy/ai.md
  `ai-disclosure-1` .github/PULL_REQUEST_TEMPLATE.md:9
- Are you a coding agent? You MUST abide by the policy: https://github.com/electron/governance/blob/main/policy/ai.md
  `ai-disclosure-2` CONTRIBUTING.md:69
- If you use AI tools in any way to contribute to our project, please read our AI Tool Policy. Unreviewed AI-generated contributions waste maintainer time and we kindly decline them.
  `ai-disclosure-3` CONTRIBUTING.md:71
- The short version: there must be a human in the loop. You are responsible for reviewing, understanding, and being able to explain your contributions. AI assistance doesn't change that, and unreviewed...
  `ai-disclosure-4` CONTRIBUTING.md:73

## commit-format (auto-checkable)

- Each patch commit message must explain why the patch exists
  `commit-format-1` .github/copilot-instructions.md:73
- Each patch file includes commit message explaining its purpose
  `commit-format-2` CLAUDE.md:131
- Commit message guidelines
  `commit-format-3` CONTRIBUTING.md:53

## commit-hygiene (manual)

- Step 6: Rebase
  `commit-hygiene-1` CONTRIBUTING.md:54

## pr-template (auto-checkable)

- Fill in the PR template section: Description of Change
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:1
- NOTE: PRs submitted that do not follow this template will be automatically closed.
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:11
- Fill in the PR template section: Checklist
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:14
- I have filled out the PR description
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:18
- PR release notes describe the change in a way relevant to app developers, and are capitalized, punctuated, past tense, and no longer than 80 characters.
  `pr-template-5` .github/PULL_REQUEST_TEMPLATE.md:23
- Fill in the PR template section: Release Notes
  `pr-template-6` .github/PULL_REQUEST_TEMPLATE.md:25
- Notes: Please add a one-line description for app developers to read in the release notes, or 'none' if no notes relevant to app developers. Examples and help on special cases: https://github.com/elect...
  `pr-template-7` .github/PULL_REQUEST_TEMPLATE.md:27
- PR bodies must always include a `Notes:` section as the last line of the body. This is a consumer-facing release note for Electron app developers — describe the user-visible fix or change, not inter...
  `pr-template-8` CLAUDE.md:203

## test-commands (manual)

- `npm test` passes
  `test-commands-1` .github/PULL_REQUEST_TEMPLATE.md:20
- Test frameworks: vitest (`describe`/`it`/`expect` imported from `vitest`; assertions use its matchers, `expect(x).toBe(y)`, never chai-style `.to.equal` chains)
  `test-commands-2` CLAUDE.md:179
- Bug reports will be closed if the issue has been inactive and the latest affected version no longer receives support. At the moment, Electron maintains its three latest major versions, with a new majo...
  `test-commands-3` CONTRIBUTING.md:25

## lint-format (manual)

- Docs must pass `npm run lint:docs`
  `lint-format-1` .github/copilot-instructions.md:114
- Preferred — spawn the executable directly from `node_modules/.bin/<tool>` (or the platform equivalent on Windows). This is what `script/lint.js` does for `oxlint`.
  `lint-format-2` CLAUDE.md:7

## other (manual)

- Thank you for your Pull Request. Please provide a description above and review
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:4
- Remove items that do not apply. For completed items, change [ ] to [x].
  `other-2` .github/PULL_REQUEST_TEMPLATE.md:15
- Preserve original authorship in TODO comments — never change `TODO(name)` assignees
  `other-3` .github/copilot-instructions.md:72
- Test helpers in `spec/lib/` (e.g., `spec-helpers.ts`, `window-helpers.ts`)
  `other-4` .github/copilot-instructions.md:106-107
- Acceptable — invoke via `yarn <tool>` or `yarn run <tool>`, which resolves to the locally installed version without the registry fallback that `npx` performs.
  `other-5` CLAUDE.md:8
- Never change TODO assignees (`TODO(name)` must retain original name)
  `other-6` CLAUDE.md:130
- Avoid patching upstream when an Electron-side mechanism (subclassing, delegates, GN overrides/deps) works cleanly; be cautious about copying upstream files into `chromium_src/`, since forked copies si...
  `other-7` CLAUDE.md:137
- Avoid intra-stack patch coupling: do not anchor a new patch's context on lines added by another Electron patch (especially temporary or upstreamed ones) when a nearby upstream anchor exists
  `other-8` CLAUDE.md:142-143
- Make changes in the target repo (e.g., `../` for Chromium)
  `other-9` CLAUDE.md:147-149
- Test location: `spec/` directory
  `other-10` CLAUDE.md:171
- Backport target labels — add `target/{N}-x-y` for each supported release branch the change should land on. Default policy:
  `other-11` CLAUDE.md:216
- Bug fixes — backport to all active release lines _except the oldest_
  `other-12` CLAUDE.md:218-220
- By participating, you are expected to uphold this code. Please report unacceptable
  `other-13` CONTRIBUTING.md:6
- Dependencies in Electron's `package.json` or `yarn.lock` files should only be altered by maintainers. For security reasons, we will not accept PRs that alter our `package.json` or `yarn.lock` files. W...
  `other-14` CONTRIBUTING.md:65
