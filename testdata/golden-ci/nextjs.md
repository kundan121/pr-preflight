# pr-preflight ci: nextjs

7 jobs run lint or test commands on pull requests. 25 steps would run in Docker with `check --run`; 7 can't run locally.

## build_and_deploy.yml / deploy-target

Image `node:lts`, from setup-node node-version-file .node-version (.github/workflows/build_and_deploy.yml:60).

1. not run (uses ${{ github.event.after }}, which only exists on GitHub): `echo "${{ github.event.after }}"` (build_and_deploy.yml:59)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
2. setup: `npm i -g "corepack@${COREPACK_VERSION}"` (+1 lines) (build_and_deploy.yml:66)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
3. lint: `RELEASE_VERSION="$(node ./scripts/check-is-release.js 2> /dev/null || :)"` (+47 lines) (build_and_deploy.yml:70)
   - env GIT_REF not set (it uses ${{ github.ref }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})

## build_and_deploy.yml / build-native

Image `node:lts`, from setup-node node-version-file .node-version (.github/workflows/build_and_deploy.yml:288).
Note: runs-on uses ${{ fromJSON(matrix.host) }}; assumed Linux.
Note: job condition `${{ needs.deploy-target.outputs.value != 'skipped' }}` can't be checked locally; assumed true.
Note: also sets up Rust; it isn't in the image.

1. other: `git config --system core.longpaths true` (build_and_deploy.yml:268)
   - condition `${{ matrix.os == 'windows' }}` can't be checked locally; assumed true
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
2. not run (GitHub action; runs only on GitHub): `vercel/setup-turborepo-remote-cache-action` (build_and_deploy.yml:281)
   - condition `${{ vars.TURBO_TEAM != '' }}` can't be checked locally; assumed true
3. setup: `npm i -g "corepack@${COREPACK_VERSION}"` (build_and_deploy.yml:296)
   - condition `${{ matrix.os != 'windows' }}` can't be checked locally; assumed true
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
4. setup: `corepack enable` (build_and_deploy.yml:300)
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
5. other: `node scripts/normalize-version-bump.js` (build_and_deploy.yml:311)
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
6. other: `pnpm dlx turbo@${TURBO_VERSION} run rust-fingerprint ${TURBO_ARGS}` (+1 lines) (build_and_deploy.yml:316)
   - condition `${{ matrix.docker && !env.NEXT_SKIP_BUILD_CACHE }}` can't be checked locally; assumed true
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
7. not run (needs Docker inside the container): `docker buildx create --use --name next-swc-builder-buildx` (+21 lines) (build_and_deploy.yml:350)
   - condition `${{ matrix.docker && steps.native-cache.outputs.cache-hit != 'true' }}` can't be checked locally; assumed true
   - env IMAGE_NAME not set (it uses ${{ matrix.docker }})
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
8. not run (needs Docker inside the container): `set -euo pipefail` (+27 lines) (build_and_deploy.yml:382)
   - condition `${{ matrix.docker && steps.native-cache.outputs.cache-hit != 'true' }}` can't be checked locally; assumed true
   - env ABI not set (it uses ${{ matrix.abi }})
   - env ARCH not set (it uses ${{ matrix.arch }})
   - env BUILD_TASK not set (it uses ${{ matrix.build_task }})
   - env CARGO_HOME_DIR not set (it uses ${{ env.HOME }})
   - env IMAGE_NAME not set (it uses ${{ matrix.docker }})
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TARGET not set (it uses ${{ matrix.target }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
9. not run (uses ${{ matrix.build_task }}, which only exists on GitHub): `echo "Host arch: $(uname -m)"` (+11 lines) (build_and_deploy.yml:429)
   - condition `${{ !matrix.docker }}` can't be checked locally; assumed true
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
10. lint: `if [[ ! -z $(ls packages/next-swc/native) ]]; then echo "DID_BUILD=true" >> $GITHUB_OUTPUT; fi` (build_and_deploy.yml:445)
   - env NEXT_SKIP_BUILD_CACHE not set (it uses ${{ contains(fromJSON('["production","staging","force-preview"]'), needs.deploy-target.outputs.value) && '1' || '' }})
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})

## build_and_deploy.yml / deploy-tarball

Image `node:lts`, from setup-node node-version-file .node-version (.github/workflows/build_and_deploy.yml:618).
Note: job condition `${{ needs.deploy-target.outputs.value != 'production' }}` can't be checked locally; assumed true.

1. other: `sudo ethtool -K eth0 tx off rx off` (build_and_deploy.yml:603)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
2. setup: `npm i -g "corepack@${COREPACK_VERSION}"` (+1 lines) (build_and_deploy.yml:624)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
3. not run (uses ${{ github.event.pull_request.head.sha || github.event.after || github.sha }}, which only exists on GitHub): `node scripts/create-preview-tarballs.js "${{ github.event.pull_request.head.sha || github.event.after || github.sha }}" "/tmp/preview-tarballs" "${{ vars.PREVIEW_BUILDS_BASE_URL }}"` (build_and_deploy.yml:646)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})
4. lint: `bash scripts/check-switchyard-tarballs.sh "/tmp/preview-tarballs"` (build_and_deploy.yml:656)
   - env TURBO_TEAM not set (it uses ${{ vars.TURBO_TEAM }})

## build_and_test.yml / changes

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. lint: `echo "DOCS_ONLY<<EOF" >> $GITHUB_OUTPUT;` (+2 lines) (build_and_test.yml:44)
2. lint: `set -euo pipefail` (+2 lines) (build_and_test.yml:51)
3. lint: `set -euo pipefail` (+6 lines) (build_and_test.yml:58)
4. lint: `set -euo pipefail` (+6 lines) (build_and_test.yml:69)
5. lint: `if [[ $(node ./scripts/check-is-release.js 2> /dev/null || :) == v* ]];` (+5 lines) (build_and_test.yml:80)

## build_and_test.yml / fetch-test-timings

Image `node:22`, from setup-node node-version 22 (.github/workflows/build_and_test.yml:167).
Note: job condition `${{ needs.changes.outputs.docs-only == 'false' }}` can't be checked locally; assumed true.

1. setup: `npm i -g "corepack@${COREPACK_VERSION}"` (+1 lines) (build_and_test.yml:174)
2. other: `echo STORE_PATH="$(pnpm store path)" >> "$GITHUB_OUTPUT"` (build_and_test.yml:187)
3. setup: `pnpm install` (build_and_test.yml:200)
4. test: `exec node run-tests.js --timings --write-timings -g 1/1` (build_and_test.yml:203)
   - env KV_REST_API_TOKEN not set (it uses ${{ secrets.KV_REST_API_TOKEN }})
   - env KV_REST_API_URL not set (it uses ${{ secrets.KV_REST_API_URL }})
5. test: `if [ ! -f test-timings.json ]; then` (+3 lines) (build_and_test.yml:210)

## build_and_test.yml / validate-bundled-docs

Image `node:24`, from setup-node node-version 24 (.github/workflows/build_and_test.yml:287).
Note: job condition `${{ needs.changes.outputs.bundled-docs == 'true' }}` can't be checked locally; assumed true.

1. setup: `set -euo pipefail` (+3 lines) (build_and_test.yml:291)
2. other: `pnpm --filter next exec taskr copy_docs` (build_and_test.yml:297)
   - env NEXT_PUBLIC_VERCEL_IMAGE_BLOB_STORE not set (it uses ${{ vars.NEXT_PUBLIC_VERCEL_IMAGE_BLOB_STORE }})
3. lint: `node test/unit/bundled-docs-check-links.mjs packages/next/dist/docs` (build_and_test.yml:301)
4. test: `pnpm exec jest --config='{"rootDir":"test/unit","transform":{}}' --runInBand --runTestsByPath test/unit/bundled-docs-markdown.test.js test/unit/bundled-docs-links.test.js` (build_and_test.yml:303)

## build_and_test.yml / ast-grep

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `ast-grep/action` (build_and_test.yml:442)

## Jobs that can't run locally

- build_and_test.yml / lint (build_and_test.yml:226): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / check-types-precompiled (build_and_test.yml:308): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-cargo-unit (build_and_test.yml:322): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-cargo-unit-miri (build_and_test.yml:351): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-turbopack-nft (build_and_test.yml:369): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-bench (build_and_test.yml:389): calls the reusable workflow ./.github/workflows/test-turbopack-rust-bench-test.yml, which isn't followed
- build_and_test.yml / rust-check (build_and_test.yml:400): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / rustdoc-check (build_and_test.yml:417): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-devlow (build_and_test.yml:476): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-turbopack-dev (build_and_test.yml:491): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-turbopack-production (build_and_test.yml:535): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-rspack-dev (build_and_test.yml:576): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-rspack-production (build_and_test.yml:625): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-next-swc-wasm (build_and_test.yml:670): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-next-napi-bindings-wasi (build_and_test.yml:704): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-unit (build_and_test.yml:743): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-next-config-ts-native-ts-dev (build_and_test.yml:766): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-next-config-ts-native-ts-prod (build_and_test.yml:794): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-unit-windows (build_and_test.yml:820): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-new-tests-dev (build_and_test.yml:843): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-new-tests-start (build_and_test.yml:872): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-new-tests-deploy (build_and_test.yml:943): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-dev (build_and_test.yml:993): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-dev-windows (build_and_test.yml:1035): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-integration-windows (build_and_test.yml:1066): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-prod-windows (build_and_test.yml:1095): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-prod (build_and_test.yml:1135): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-firefox-safari (build_and_test.yml:1173): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-cache-components-dev (build_and_test.yml:1213): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-cache-components-prod (build_and_test.yml:1251): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed
- build_and_test.yml / test-switchyard-prod (build_and_test.yml:1294): calls the reusable workflow ./.github/workflows/build_reusable.yml, which isn't followed

21 other PR jobs have no lint or test step and are left out.
