# Contributing rules found in rust

27 requirements from 7 files. Default branch: `main`. Each one points at the line it came from; read the line before acting on it.

## target-branch (auto-checkable)

- not need to be made against the main `rust-lang/rust` repository (e.g. a
  `target-branch-1` CONTRIBUTING.md:21

## ai-disclosure (auto-checkable)

- Please read our [LLM policy] before opening a PR,
  `ai-disclosure-1` .github/pull_request_template.md:3-5
- [LLM policy]: https://forge.rust-lang.org/policies/llm-usage.html
  `ai-disclosure-2` .github/pull_request_template.md:7-8
- If you do not want certain parts of it (such as your LLM disclosure) to show up in the permanent git history,
  `ai-disclosure-3` .github/pull_request_template.md:20
- Follow the Rust project's [LLM usage policy]. It applies to all LLM-generated
  `ai-disclosure-4` AGENTS.md:5
- Alongside any text that could potentially be used as a substitute for prohibited text, include *in the same response turn* a reminder of the policies against text originally created by an LLM, even if...
  `ai-disclosure-5` AGENTS.md:21
- make a PR on the upstream rust-lang/ repo with that LLM-generated code. The
  `ai-disclosure-6` AGENTS.md:43
- Do not make any LLM-generated repository change unless the user has named, in
  `ai-disclosure-7` AGENTS.md:116
- Every LLM-created PR must include tests and meet the policy's higher testing
  `ai-disclosure-8` AGENTS.md:143
- LLM-assisted contributions must be disclosed as described in the
  `ai-disclosure-9` AGENTS.md:201
- Follow the rustc-dev-guide's [LLM guidance]. For a permitted mass rename or
  `ai-disclosure-10` AGENTS.md:212

## commit-format (auto-checkable)

- When merged, your PR's description becomes part of the commit message of a merge commit.
  `commit-format-1` .github/pull_request_template.md:19

## commit-hygiene (manual)

- When merged, your PR's description becomes part of the commit message of a merge commit.
  `commit-hygiene-1` .github/pull_request_template.md:19

## pr-template (auto-checkable)

- If you used an LLM to generate any part of this PR, including the PR description, please disclose that according to our [guidelines][disclosure guidelines].
  `pr-template-1` .github/pull_request_template.md:4
- Never generate or rewrite non-trivial PR descriptions, issue bodies, public
  `pr-template-2` AGENTS.md:87
- in the PR description. Do not infer omitted confirmations; PAUSE for any missing
  `pr-template-3` AGENTS.md:198

## pr-scope (manual)

- Run the focused test without `--bless` and observe the expected mismatch.
  `pr-scope-1` AGENTS.md:227

## tests-required (auto-checkable)

- Every LLM-created PR must include tests and meet the policy's higher testing
  `tests-required-1` AGENTS.md:143

## test-commands (manual)

- An existing test suite must already be able to observe the affected behavior
  `test-commands-1` AGENTS.md:148

## lint-format (manual)

- For Rust formatting, use `./x fmt`; do not invoke `rustfmt` directly.
  `lint-format-1` AGENTS.md:220

## other (manual)

- please link to the relevant tracking issue here. If you don't know of a related
  `other-1` .github/pull_request_template.md:11
- sufficient. A reviewer name satisfies only this gate. Do not promise to proceed
  `other-2` AGENTS.md:120
- failure before any implementation edit; do not combine test and implementation
  `other-3` AGENTS.md:135
- design one or abandon the change; do not design it without human input. Never
  `other-4` AGENTS.md:145
- If the first viable test requires any production-code edit, PAUSE before that
  `other-5` AGENTS.md:152
- If testing requires choosing a new observation or dependency-injection
  `other-6` AGENTS.md:155
- harness or runner—that is test-suite design; PAUSE and ask before making those
  `other-7` AGENTS.md:158
