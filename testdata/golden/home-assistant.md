# Contributing rules found in home-assistant

56 requirements from 25 files. Default branch: `dev`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- Create a Pull Request against the dev branch of Home Assistant.
  `target-branch-1` CONTRIBUTING.md:11

## ai-disclosure (auto-checkable)

- Developer tooling (CI, GitHub workflows, linters and checkers, scripts, AI instructions, code owners)
  `ai-disclosure-1` .github/PULL_REQUEST_TEMPLATE.md:39
- AI tools are welcome, but contributors are responsible for *fully*
  `ai-disclosure-2` .github/PULL_REQUEST_TEMPLATE.md:60-62
- Flag comments that over-explain straightforward code, narrate the obvious, or read like AI commentary (multi-sentence justifications for a single line).
  `ai-disclosure-3` AGENTS.md:19
- Our maintainers dedicate their time and expertise to reviewing contributions. Submitting AI-generated content that you have not personally reviewed and understood wastes that time and will not be acce...
  `ai-disclosure-4` AI_POLICY.md:5
- We don't mind if you use AI tools to help you write. However, do not have tools post unreviewed content on your behalf. Keep responses to the minimum needed to communicate your intent. We may hide any...
  `ai-disclosure-5` AI_POLICY.md:13
- If you are opening a pull request, we expect you to be able to explain the proposed changes in your own words. This includes the pull request description and responses to questions. If you use AI to h...
  `ai-disclosure-6` AI_POLICY.md:15
- Do not use AI to generate answers to questions from maintainers. You should understand and be able to explain your own work. Using AI to improve grammar or clarity is fine, but the substance of your r...
  `ai-disclosure-7` AI_POLICY.md:17
- If you wish to include context from an interaction with AI in your comments, it must be in a quote block (e.g., using `>`) and disclosed as such. It must be accompanied by your own commentary explaini...
  `ai-disclosure-8` AI_POLICY.md:19
- We understand that AI is useful when communicating as a non-native English speaker. Using AI to improve the grammar or clarity of text you have written yourself is fine. If you are using AI to transla...
  `ai-disclosure-9` AI_POLICY.md:23
- AI can be a helpful tool for writing code and documentation. However, due to the foundational open source nature of our projects, we require a human in the loop who understands the work produced by AI...
  `ai-disclosure-10` AI_POLICY.md:27
- All contributions must be reviewed and understood by the contributor before submission. You should be able to explain every change in a pull request you submit. Pull requests that appear to be unrevie...
  `ai-disclosure-11` AI_POLICY.md:29
- Some of our projects use AI tools to assist with code reviews, issue triaging, reporting, and other project management tasks. These tools may leave comments on pull requests or issues. As with any aut...
  `ai-disclosure-12` AI_POLICY.md:33
- If an AI tool leaves a comment on your contribution, treat it as you would any other review comment. If you believe it is incorrect, say so; a brief explanation is sufficient. Maintainers always have...
  `ai-disclosure-13` AI_POLICY.md:35
- short: AI tools are welcome as an aid, but you must fully understand and be
  `ai-disclosure-14` CONTRIBUTING.md:26

## linked-issue (auto-checkable)

- This PR fixes or closes issue: fixes #
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE.md:47

## commit-hygiene (manual)

- Do NOT amend, squash, or rebase commits that have already been pushed to the PR branch after the PR is opened - Reviewers need to follow the commit history, as well as see what changed since their las...
  `commit-hygiene-1` AGENTS.md:7

## pr-template (auto-checkable)

- Please, DO NOT DELETE ANY TEXT from this template! (unless instructed).
  `pr-template-1` .github/PULL_REQUEST_TEMPLATE.md:3
- Fill in the PR template section: Breaking change
  `pr-template-2` .github/PULL_REQUEST_TEMPLATE.md:5
- This piece of text is published with the release notes, so it helps if you
  `pr-template-3` .github/PULL_REQUEST_TEMPLATE.md:9
- Fill in the PR template section: Proposed change
  `pr-template-4` .github/PULL_REQUEST_TEMPLATE.md:15
- Fill in the PR template section: Type of change
  `pr-template-5` .github/PULL_REQUEST_TEMPLATE.md:24
- Fill in the PR template section: Additional information
  `pr-template-6` .github/PULL_REQUEST_TEMPLATE.md:41
- Please be sure to fill out additional details, if applicable.
  `pr-template-7` .github/PULL_REQUEST_TEMPLATE.md:44
- Fill in the PR template section: Checklist
  `pr-template-8` .github/PULL_REQUEST_TEMPLATE.md:53
- For the updated dependencies a diff between library versions and ideally a link to the changelog/release notes is added to the PR description.
  `pr-template-9` .github/PULL_REQUEST_TEMPLATE.md:85
- When opening a pull request, use the repository's PR template (`.github/PULL_REQUEST_TEMPLATE.md`). NEVER REMOVE ANYTHING from the template.
  `pr-template-10` AGENTS.md:11
- Start review comments with a short, one-sentence summary of the suggested fix.
  `pr-template-11` AGENTS.md:16
- Flag comments that over-explain straightforward code, narrate the obvious, or read like AI commentary (multi-sentence justifications for a single line).
  `pr-template-12` AGENTS.md:19
- Check that the PR description is complete and filled in according to the PR template in `.github/PULL_REQUEST_TEMPLATE.md`. Every section and checklist item from the template must be present, except t...
  `pr-template-13` AGENTS.md:22
- Skip the PR template check for pull requests generated by automated dependency bots. These are identifiable by their description: Renovate PRs contain "This PR was generated by [Mend Renovate]" and De...
  `pr-template-14` AGENTS.md:23
- We do not allow autonomous agents to be used for contributing to our projects. We will close any pull requests or issues that we believe were created autonomously, and may mark automated comments as s...
  `pr-template-15` AI_POLICY.md:9
- If you are opening a pull request, we expect you to be able to explain the proposed changes in your own words. This includes the pull request description and responses to questions. If you use AI to h...
  `pr-template-16` AI_POLICY.md:15

## test-commands (manual)

- Local tests pass. Your PR cannot be merged unless tests pass
  `test-commands-1` .github/PULL_REQUEST_TEMPLATE.md:67
- Use `uv run --no-sync pytest` to run tests
  `test-commands-2` AGENTS.md:41
- Prefer `@pytest.mark.usefixtures` over arguments, if the argument is not going to be used.
  `test-commands-3` AGENTS.md:45
- If multiple tests share most of their code, use `pytest.mark.parametrize` to merge them into a single parameterized test instead of duplicating the body. Use `pytest.param` with an `id` parameter to n...
  `test-commands-4` AGENTS.md:47

## lint-format (manual)

- The code has been formatted using Ruff (`ruff format homeassistant tests`)
  `lint-format-1` .github/PULL_REQUEST_TEMPLATE.md:71
- Do not comment on code style, formatting or linting issues.
  `lint-format-2` AGENTS.md:17
- Asserts that exist only to narrow types for the type checker must be placed behind an `if TYPE_CHECKING:` guard, so they are not executed at runtime.
  `lint-format-3` AGENTS.md:69

## other (manual)

- write it towards our users, not us.
  `other-1` .github/PULL_REQUEST_TEMPLATE.md:10
- Describe the big picture of your changes here to communicate to the
  `other-2` .github/PULL_REQUEST_TEMPLATE.md:17-19
- NOTE: Please, check only 1! box!
  `other-3` .github/PULL_REQUEST_TEMPLATE.md:27-28
- Link to documentation pull request:
  `other-4` .github/PULL_REQUEST_TEMPLATE.md:49-51
- creating the PR. If you're unsure about any of them, don't hesitate to ask.
  `other-5` .github/PULL_REQUEST_TEMPLATE.md:56
- Do not remove checkboxes that are not checked — leave all unchecked checkboxes in place so reviewers can see which options were not selected.
  `other-6` AGENTS.md:12
- A Pull Request with a dependency version bump should only contain changes required for the version bump. If the PR includes other changes, request that they are removed from the PR.
  `other-7` AGENTS.md:20-21
- When a PR has the `waiting-for-upstream` label, or its description says it waits for an unreleased library version, do not flag methods, attributes or constants missing from the currently pinned versi...
  `other-8` AGENTS.md:24
- When writing or modifying tests, ensure all test function parameters have type annotations.
  `other-9` AGENTS.md:43
- Avoid using conditions/branching in tests. Instead, either split tests or adjust the test parametrization to cover all cases without branching.
  `other-10` AGENTS.md:46
- Don't edit `actions.lock` by hand. On a merge conflict, take the version from `dev` and run `gh actions-lock --no-narrow` again.
  `other-11` AGENTS.md:54
- Autonomous contributions are not accepted: a human must review, understand,
  `other-12` AGENTS.md:76-77
- Do not comment on the user's behalf. Do not post issue comments, pull
  `other-13` AGENTS.md:80
- Read How to get faster PR reviews by Kubernetes (but skip step 0 and 1)
  `other-14` CONTRIBUTING.md:7-10
- Still interested? Then you should take a peek at the contributor documentation to get more details.
  `other-15` CONTRIBUTING.md:13
- agents are not accepted.
  `other-16` CONTRIBUTING.md:28
