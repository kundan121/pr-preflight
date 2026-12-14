# Contributing rules found in go

11 requirements from 3 files. Default branch: `master`. Each one points at the line it came from; read the line before acting on it.

## dco-signoff (auto-checkable)

- We do not use Signed-off-by lines in Go. Please don't add them.
  `dco-signoff-1` .github/PULL_REQUEST_TEMPLATE:23

## cla (manual)

- Our Gerrit server & GitHub bots enforce CLA compliance instead.
  `cla-1` .github/PULL_REQUEST_TEMPLATE:24

## linked-issue (auto-checkable)

- If there is a corresponding issue, add either `Fixes #1234` or `Updates #1234`
  `linked-issue-1` .github/PULL_REQUEST_TEMPLATE:19

## commit-format (auto-checkable)

- The PR title is formatted as follows: `net/http: frob the quux before blarfing`
  `commit-format-1` .github/PULL_REQUEST_TEMPLATE:9
- Keep the title as short as possible, ideally 72 characters or shorter
  `commit-format-2` .github/PULL_REQUEST_TEMPLATE:15
- The first PR comment (this one) is wrapped at around 72 characters, unless it's
  `commit-format-3` .github/PULL_REQUEST_TEMPLATE:17

## other (manual)

- comment (this text) used to generate the subject and body of
  `other-1` .github/PULL_REQUEST_TEMPLATE:2
- Please ensure you adhere to every item in this list.
  `other-2` .github/PULL_REQUEST_TEMPLATE:5
- Delete these instructions once you have read and applied them
  `other-3` .github/PULL_REQUEST_TEMPLATE:25
- What version of Go are you using (`go version`)?
  `other-4` CONTRIBUTING.md:21-25
- Please read the Contribution Guidelines before sending patches.
  `other-5` CONTRIBUTING.md:31
