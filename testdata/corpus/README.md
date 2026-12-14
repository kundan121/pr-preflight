# Test corpus

Contributing files from 20 real repos, used as read-only test input for the rule
extractor. `manifest.tsv` pins each repo to a commit.

- **mode=copy** (15 repos, MIT / Apache-2.0 / BSD-3-Clause): the files are
  committed under `<name>/repo/`, keeping their upstream paths. Each directory has a
  `SOURCE.md` (origin, commit, file list) and the upstream licence as `UPSTREAM-*`.
  These files belong to their authors and stay under their own licences, not this
  repo's MIT licence.
- **mode=fetch** (5 repos: MISP, topgrade, warewulf, tldraw, node): not committed,
  because the licence is copyleft or wasn't clear to me. Fetch them locally into the
  gitignored `testdata/corpus-fetched/` when needed.

Only these files are kept: CONTRIBUTING*, PR templates, CODE_OF_CONDUCT*,
AGENTS.md, CLAUDE.md, AI_POLICY*, copilot instructions, `.github/workflows/`,
DCO/CLA bot configs, changeset config, commitlint/lefthook/husky configs, and the
root Makefile. Images and symlinks are skipped.

Regenerate (in Docker, from the repo root):

```sh
docker build -f Dockerfile.dev -t pr-preflight-dev .
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev bash scripts/fetch-corpus.sh        # copy repos
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev bash scripts/fetch-corpus.sh --all  # plus fetch repos
```

The hand-written rules for five of these repos live in `../groundtruth/`; see
`docs/ground-truth.md`.
