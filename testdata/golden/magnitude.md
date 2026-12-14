# Contributing rules found in magnitude

15 requirements from 21 files. Default branch: `main`. Each one points at the line it came from; read the line before acting on it.

## ai-disclosure (auto-checkable)

- It is expected that contributions involve AI-generated content. However, to facilate useful discussion, issues and PRs should include human-written descriptions. Ideally, designate human and AI writte...
  `ai-disclosure-1` CONTRIBUTING.md:5
- If a PR involves an implementation that is one-shot by an agent with no meaningful human steering or validation, it is preferrable to submit an Issue instead.
  `ai-disclosure-2` CONTRIBUTING.md:16
- A human written description somewhere, AI written portion optional
  `ai-disclosure-3` CONTRIBUTING.md:21
- Explanation of testing conducted - preferably "AI-manual" or even better "Human-manual" rather than strawman unit tests
  `ai-disclosure-4` CONTRIBUTING.md:23

## changeset (auto-checkable)

- The repo uses changesets (.changeset/config.json); PRs usually need a changeset file.
  `changeset-1` .changeset/config.json:1
- A corresponding patch changeset with a brief single-line descriptor
  `changeset-2` CONTRIBUTING.md:20

## pr-template (auto-checkable)

- Clear justification for the change and the implemented approach
  `pr-template-1` CONTRIBUTING.md:19
- Explanation of testing conducted - preferably "AI-manual" or even better "Human-manual" rather than strawman unit tests
  `pr-template-2` CONTRIBUTING.md:23

## pr-scope (manual)

- No particular domains of the codebase are necessarily on or off-limits for contributions, but targetted, clearly scoped changes that solve a specific bug are most likely to be accepted.
  `pr-scope-1` CONTRIBUTING.md:26

## tests-required (auto-checkable)

- Do not include unit tests that do not demonstrate a meaningful property of the system
  `tests-required-1` CONTRIBUTING.md:24

## lint-format (manual)

- logic and control flow. Layers of validation, guards or ceremony must
  `lint-format-1` AGENTS.md:27

## other (manual)

- Contributions should be conducted through GitHub Issues and PRs.
  `other-1` CONTRIBUTING.md:3
- Issues and PRs should be created to address a real, user-facing suggestion or concern - not arbitrary code quality or internal tooling problems, unless those actually affect you as a contributor and a...
  `other-2` CONTRIBUTING.md:7
- Any PR should involve:
  `other-3` CONTRIBUTING.md:18
- Implementation that is aligned with codebase patterns and high quality
  `other-4` CONTRIBUTING.md:22
