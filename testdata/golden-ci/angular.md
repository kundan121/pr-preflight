# pr-preflight ci: angular

7 jobs run lint or test commands on pull requests. 28 steps would run in Docker with `check --run`; 15 can't run locally.

## pr.yml / lint

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:21).

1. setup: `pnpm install --frozen-lockfile` (pr.yml:23)
2. lint: `pnpm tslint` (pr.yml:25)
3. lint: `pnpm ts-circular-deps:check` (pr.yml:27)
4. other: `pnpm ng-dev pullapprove verify` (pr.yml:29)
5. other: `pnpm ng-dev ngbot verify` (pr.yml:31)
6. lint: `pnpm check-tooling-setup` (pr.yml:33)
7. other: `pnpm ng-dev misc validate-skills` (pr.yml:35)
8. not run (uses ${{ github.event.pull_request.base.sha }}, which only exists on GitHub): `pnpm ng-dev commit-message validate-range ${{ github.event.pull_request.base.sha }} ${{ github.event.pull_request.head.sha }}` (pr.yml:37)
9. not run (uses ${{ github.event.pull_request.base.sha }}, which only exists on GitHub): `pnpm ng-dev format changed --check ${{ github.event.pull_request.base.sha }}` (pr.yml:39)
10. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/linting/licenses` (pr.yml:41)

## pr.yml / devtools

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:49).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:53)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:55)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:57)
4. test: `pnpm devtools:test` (pr.yml:59)
5. test: `pnpm devtools:build:chrome` (pr.yml:61)

## pr.yml / test

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:75).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:77)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:79)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:81)
4. test: `pnpm test:ci` (pr.yml:83)

## pr.yml / integration-tests

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:99).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:101)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:103)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:105)
4. test: `pnpm integration-tests:ci` (pr.yml:107)

## pr.yml / adev

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:114).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:116)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:118)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:120)
4. test: `pnpm bazel test //adev/...` (pr.yml:122)

## pr.yml / vscode-ng-language-service

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:131).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:133)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:135)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:137)
4. test: `pnpm bazel test //vscode-ng-language-service/...` (pr.yml:139)

## pr.yml / zone-js

Image `node:lts`, from checkout-and-setup-node (.github/workflows/pr.yml:146).

1. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/setup` (pr.yml:148)
2. not run (GitHub action; runs only on GitHub): `angular/dev-infra/github-actions/bazel/configure-remote` (pr.yml:150)
3. setup: `pnpm install --frozen-lockfile` (pr.yml:152)
4. test: `pnpm bazel build \` (+3 lines) (pr.yml:154)
5. test: `rm -Rf packages/zone.js/build` (+7 lines) (pr.yml:160)
6. other: `pnpm -C packages/zone.js promisefinallytest` (pr.yml:173)
7. test: `pnpm -C packages/zone.js jest:test` (pr.yml:174)
8. test: `pnpm -C packages/zone.js jest:nodetest` (pr.yml:175)
9. test: `pnpm -C packages/zone.js vitest:test` (pr.yml:176)
10. test: `pnpm -C packages/zone.js vitest-globals:test` (pr.yml:177)
11. other: `pnpm -C packages/zone.js electrontest` (pr.yml:178)
12. test: `pnpm -C packages/zone.js/test/typings test` (pr.yml:179)

1 other PR jobs have no lint or test step and are left out.
