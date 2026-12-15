# pr-preflight ci: codex-lb

16 jobs run lint or test commands on pull requests. 25 steps would run in Docker with `check --run`; 12 can't run locally.

## ci.yml / contributors

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. lint: `python .github/scripts/check_all_contributors.py` (ci.yml:76)
   - env GITHUB_TOKEN not set (it uses ${{ github.token }})

## ci.yml / frontend-lint

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:110).
Note: job condition `needs.changes.outputs.frontend == 'true'` can't be checked locally; assumed true.

1. lint: `make frontend-lint` (ci.yml:125)

## ci.yml / frontend-typecheck

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:140).
Note: job condition `needs.changes.outputs.frontend == 'true'` can't be checked locally; assumed true.

1. lint: `make frontend-typecheck` (ci.yml:155)

## ci.yml / frontend-test

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:173).
Note: job condition `needs.changes.outputs.frontend == 'true'` can't be checked locally; assumed true.

1. test: `make frontend-test-fast` (ci.yml:190)

## ci.yml / dashboard-browser-smoke

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:240).
Note: job condition `needs.changes.outputs.backend == 'true' || needs.changes.outputs.frontend == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:261)
2. setup: `make frontend-install` (ci.yml:268)
3. setup: `cd frontend && bun run playwright install --with-deps chromium` (ci.yml:271)
4. test: `make test-dashboard-browser-smoke` (ci.yml:274)

## ci.yml / lint

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:289)
2. lint: `make lint` (ci.yml:296)

## ci.yml / typecheck

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:311)
2. lint: `make typecheck` (ci.yml:318)

## ci.yml / rust

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.changes.outputs.rust == 'true'` can't be checked locally; assumed true.

1. setup: `rustup toolchain install 1.99.1 --profile minimal --component clippy,rustfmt` (ci.yml:333)
2. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:336)
3. lint: `make rust-check` (ci.yml:354)
4. test: `uv sync --dev --frozen` (+2 lines) (ci.yml:357)

## ci.yml / test

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:398).

1. test: `echo "Backend files unchanged; required pytest context satisfied."` (ci.yml:388)
   - condition `needs.changes.outputs.backend != 'true'` can't be checked locally; assumed true
2. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:415)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true
3. not run (uses ${{ matrix.slice.name }}, which only exists on GitHub): `make test-${{ matrix.slice.name }}` (ci.yml:423)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true

## ci.yml / test-integration-core

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:453).
Note: matrix: only the first combination (shard=1).

1. test: `echo "Backend files unchanged; required pytest context satisfied."` (ci.yml:443)
   - condition `needs.changes.outputs.backend != 'true'` can't be checked locally; assumed true
2. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:470)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true
3. test: `make test-integration-core-1` (ci.yml:478)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true

## ci.yml / test-postgres

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:551).
Note: uses services (postgres); they aren't started, so failures here are marked as possibly environment-caused.

1. test: `echo "Backend files unchanged; required PostgreSQL context satisfied."` (ci.yml:541)
   - condition `needs.changes.outputs.backend != 'true'` can't be checked locally; assumed true
2. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:568)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true
3. test: `make test-postgres` (ci.yml:576)
   - condition `needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true

## ci.yml / migration-check

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.changes.outputs.migrations == 'true' || needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:592)
2. lint: `make migration-check` (ci.yml:599)

## ci.yml / migration-check-postgres

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: uses services (postgres); they aren't started, so failures here are marked as possibly environment-caused.
Note: job condition `needs.changes.outputs.migrations == 'true' || needs.changes.outputs.backend == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `astral-sh/setup-uv` (ci.yml:628)
2. lint: `make migration-check-postgres` (ci.yml:635)

## ci.yml / helm-lint

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.changes.outputs.helm == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `azure/setup-helm` (ci.yml:746)
2. setup: `set -euo pipefail` (+19 lines) (ci.yml:756)
3. lint: `make helm-check` (ci.yml:779)

## ci.yml / nix-flake

Image `oven/bun:1.4.4`, from setup-bun bun-version 1.4.4 (.github/workflows/ci.yml:848).
Note: job condition `needs.changes.outputs.nix == 'true'` can't be checked locally; assumed true.

1. setup: `cd frontend` (+6 lines) (ci.yml:863)
2. not run (GitHub action; runs only on GitHub): `DeterminateSystems/nix-installer-action` (ci.yml:873)
3. lint: `nix flake check --print-build-logs` (ci.yml:876)

## simplicity-budgets.yml / budgets

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. other: `labels="$(python3 .github/scripts/fetch_pr_labels.py)"` (+2 lines) (simplicity-budgets.yml:46)
   - env GH_TOKEN not set (it uses ${{ github.token }})
   - env PR_NUMBER not set (it uses ${{ github.event.pull_request.number }})
2. lint: `python3 .github/scripts/check_simplicity_budgets.py` (simplicity-budgets.yml:63)

13 other PR jobs have no lint or test step and are left out.
