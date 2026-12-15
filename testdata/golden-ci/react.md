# pr-preflight ci: react

20 jobs run lint or test commands on pull requests. 87 steps would run in Docker with `check --run`; 2 can't run locally.

## compiler_playground.yml / playground

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/compiler_playground.yml:32).

1. setup: `yarn install --frozen-lockfile` in `compiler` (compiler_playground.yml:42)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. setup: `yarn install --frozen-lockfile` in `compiler/apps/playground` (compiler_playground.yml:45)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. lint: `echo "playwright_version=$(npm ls @playwright/test | grep @playwright | sed 's/.*@//' | head -1)" >> "$GITHUB_OUTPUT"` in `compiler/apps/playground` (compiler_playground.yml:47)
4. setup: `npx playwright install --with-deps chromium` in `compiler/apps/playground` (compiler_playground.yml:56)
   - condition `steps.cache_playwright_browsers.outputs.cache-hit != 'true'` can't be checked locally; assumed true
5. test: `CI=true yarn test` in `compiler/apps/playground` (compiler_playground.yml:58)
6. test: `ls -R test-results` in `compiler/apps/playground` (compiler_playground.yml:59)

## compiler_rust.yml / rust

Image `rust:latest`, from rust-toolchain (.github/workflows/compiler_rust.yml:33).
Note: also sets up Node.js; it isn't in the image.

1. setup: `yarn install --frozen-lockfile` in `compiler` (compiler_rust.yml:59)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. lint: `cargo check` in `compiler` (compiler_rust.yml:63)
3. build: `cargo build` in `compiler` (compiler_rust.yml:64)
4. test: `cargo test --workspace` in `compiler` (compiler_rust.yml:65)
5. test: `bash scripts/test-babel-ast.sh` in `compiler` (compiler_rust.yml:66)
6. test: `bash scripts/test-rust-port.sh` in `compiler` (compiler_rust.yml:67)

## compiler_typescript.yml / lint

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/compiler_typescript.yml:43).

1. setup: `yarn install --frozen-lockfile` in `compiler` (compiler_typescript.yml:55)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. lint: `yarn workspace babel-plugin-react-compiler lint` in `compiler` (compiler_typescript.yml:57)

## compiler_typescript.yml / jest

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/compiler_typescript.yml:65).

1. setup: `yarn install --frozen-lockfile` in `compiler` (compiler_typescript.yml:75)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. test: `yarn workspace babel-plugin-react-compiler jest` in `compiler` (compiler_typescript.yml:77)

## compiler_typescript.yml / test

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/compiler_typescript.yml:89).

1. setup: `yarn install --frozen-lockfile` in `compiler` (compiler_typescript.yml:99)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. not run (uses ${{ matrix.workspace_name }}, which only exists on GitHub): `xvfb-run -a yarn workspace ${{ matrix.workspace_name }} test` (compiler_typescript.yml:101)
   - condition `runner.os == 'Linux' && matrix.workspace_name == 'react-forgive'` can't be checked locally; assumed true
3. not run (uses ${{ matrix.workspace_name }}, which only exists on GitHub): `yarn workspace ${{ matrix.workspace_name }} test` (compiler_typescript.yml:103)
   - condition `matrix.workspace_name != 'react-forgive'` can't be checked locally; assumed true

## runtime_build_and_test.yml / check_generated_fizz_runtime

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:172).

1. build: `rm -rf build` (runtime_build_and_test.yml:183)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:185)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. lint: `yarn generate-inline-fizz-runtime` (+1 lines) (runtime_build_and_test.yml:187)

## runtime_build_and_test.yml / test

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:254).
Note: matrix: only the first combination (params=-r=stable --env=development, shard=1/5).

1. build: `rm -rf build` (runtime_build_and_test.yml:265)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:267)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. setup: `yarn --cwd compiler install --frozen-lockfile` (runtime_build_and_test.yml:269)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
4. other: `node --version` (runtime_build_and_test.yml:271)
5. test: `yarn test -r=stable --env=development --ci --shard=1/5` (runtime_build_and_test.yml:272)

## runtime_build_and_test.yml / test_fizz_flight_node20

Image `node:20.19.0`, from setup-node node-version 20.19.0 (.github/workflows/runtime_build_and_test.yml:286).
Note: matrix: only the first combination (env=development, release_channel=stable).

1. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:290)
2. test: `yarn test --release-channel=stable --env=development --ci --testPathPatterns='Fizz|Flight'` (runtime_build_and_test.yml:291)

## runtime_build_and_test.yml / test-linter

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:300).

1. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:310)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. setup: `yarn install --frozen-lockfile` in `compiler` (runtime_build_and_test.yml:313)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. build: `./scripts/react-compiler/build-compiler.sh && ./scripts/react-compiler/link-compiler.sh` (runtime_build_and_test.yml:317)
4. lint: `yarn workspace eslint-plugin-react-hooks test` (runtime_build_and_test.yml:318)

## runtime_build_and_test.yml / build_and_lint

Image `eclipse-temurin:11.0.22`, from setup-java java-version 11.0.22 (.github/workflows/runtime_build_and_test.yml:337).
Note: matrix: only the first combination (release_channel=stable, worker_id=0).
Note: also sets up Node.js; it isn't in the image.

1. build: `rm -rf build` (runtime_build_and_test.yml:355)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:357)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. setup: `yarn --cwd compiler install --frozen-lockfile` (runtime_build_and_test.yml:359)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
4. other: `Wait for Java setup` (runtime_build_and_test.yml:370)
5. build: `yarn build --index=0 --total=25 --r=stable --ci` (runtime_build_and_test.yml:372)
6. lint: `yarn lint-build` (runtime_build_and_test.yml:378)

## runtime_build_and_test.yml / test_build

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:451).
Note: matrix: only the first combination (shard=1/10, test_params=-r=stable --env=development).

1. build: `rm -rf build` (runtime_build_and_test.yml:438)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:462)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. setup: `yarn --cwd compiler install --frozen-lockfile` (runtime_build_and_test.yml:464)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
4. other: `Wait for archived build` (runtime_build_and_test.yml:466)
5. build: `ls -R build` (runtime_build_and_test.yml:468)
6. other: `node --version` (runtime_build_and_test.yml:470)
7. test: `yarn test --build -r=stable --env=development --shard=1/10 --ci` (runtime_build_and_test.yml:471)

## runtime_build_and_test.yml / test_build_devtools

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:500).
Note: matrix: only the first combination (shard=1/5).

1. build: `rm -rf build` (runtime_build_and_test.yml:490)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:511)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. other: `Wait for archived build` (runtime_build_and_test.yml:513)
4. build: `ls -R build` (runtime_build_and_test.yml:515)
5. other: `node --version` (runtime_build_and_test.yml:517)
6. test: `yarn test --build --project=devtools -r=experimental --shard=1/5 --ci` (runtime_build_and_test.yml:518)

## runtime_build_and_test.yml / check_release_dependencies

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:672).

1. build: `rm -rf build` (runtime_build_and_test.yml:662)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:683)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. other: `Wait for archived build` (runtime_build_and_test.yml:685)
4. build: `ls -R build` (runtime_build_and_test.yml:687)
5. lint: `yarn check-release-dependencies` (runtime_build_and_test.yml:689)

## runtime_build_and_test.yml / RELEASE_CHANNEL_stable_yarn_test_dom_fixtures

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:709).

1. build: `rm -rf build` (runtime_build_and_test.yml:699)
2. setup: `yarn --cwd fixtures/dom install --frozen-lockfile` (runtime_build_and_test.yml:719)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. other: `Wait for archived build` (runtime_build_and_test.yml:721)
4. build: `ls -R build` (runtime_build_and_test.yml:723)
5. test: `yarn predev` (+1 lines) in `fixtures/dom` (runtime_build_and_test.yml:725)

## runtime_build_and_test.yml / run_fixtures_flight_tests

Image `node:lts`, from setup-node (.github/workflows/runtime_build_and_test.yml:756).
Note: matrix: only the first combination (node_version=default).

1. build: `rm -rf build` (runtime_build_and_test.yml:746)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:770)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. setup: `yarn --cwd fixtures/flight install --frozen-lockfile` (runtime_build_and_test.yml:772)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
4. lint: `npx --offline playwright --version` (+2 lines) in `fixtures/flight` (runtime_build_and_test.yml:774)
5. setup: `npx playwright install --with-deps chromium` in `fixtures/flight` (runtime_build_and_test.yml:787)
   - condition `steps.cache_playwright_browsers.outputs.cache-hit != 'true'` can't be checked locally; assumed true
6. other: `Wait for archived build` (runtime_build_and_test.yml:791)
7. build: `ls -R build` (runtime_build_and_test.yml:793)
8. test: `yarn test` in `fixtures/flight` (runtime_build_and_test.yml:795)

## runtime_build_and_test.yml / runtime_playwright_chromium_cache

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:891).

1. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:902)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
2. lint: `echo "playwright_version=$(npm ls @playwright/test | grep @playwright | sed 's/.*@//' | head -1)" >> "$GITHUB_OUTPUT"` (runtime_build_and_test.yml:904)

## runtime_build_and_test.yml / run_react_devtools_cdt_mcp_e2e_tests

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_build_and_test.yml:984).

1. build: `rm -rf build` (runtime_build_and_test.yml:974)
2. setup: `yarn install --frozen-lockfile` (runtime_build_and_test.yml:995)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. lint: `echo "executable_path=$(node -e 'process.stdout.write(require("playwright").chromium.executablePath())')" >> "$GITHUB_OUTPUT"` (+1 lines) (runtime_build_and_test.yml:1003)
4. other: `Wait for archived build` (runtime_build_and_test.yml:1008)
5. test: `yarn --cwd packages/react-devtools-cdt-mcp test:e2e:ci` (runtime_build_and_test.yml:1010)
   - env CHROME_EXECUTABLE_PATH not set (it uses ${{ steps.playwright_chromium.outputs.executable_path }})

## runtime_eslint_plugin_e2e.yml / test

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/runtime_eslint_plugin_e2e.yml:37).
Note: matrix: only the first combination (eslint_major=6).

1. build: `rm -rf build` (runtime_eslint_plugin_e2e.yml:47)
2. setup: `yarn install --frozen-lockfile` (runtime_eslint_plugin_e2e.yml:49)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. setup: `yarn --cwd compiler install --frozen-lockfile` (runtime_eslint_plugin_e2e.yml:51)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
4. other: `yarn --frozen-lockfile` in `./fixtures/eslint-v6` (runtime_eslint_plugin_e2e.yml:53)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
5. build: `node build.mjs` in `fixtures/eslint-v6` (runtime_eslint_plugin_e2e.yml:57)
6. lint: `yarn lint` in `./fixtures/eslint-v6` (runtime_eslint_plugin_e2e.yml:60)

## shared_lint.yml / prettier

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/shared_lint.yml:25).

1. build: `rm -rf build` (shared_lint.yml:35)
2. setup: `yarn install --frozen-lockfile` (shared_lint.yml:37)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. lint: `yarn prettier-check` (shared_lint.yml:39)

## shared_lint.yml / eslint

Image `node:lts`, from setup-node node-version-file .nvmrc (.github/workflows/shared_lint.yml:46).

1. build: `rm -rf build` (shared_lint.yml:56)
2. setup: `yarn install --frozen-lockfile` (shared_lint.yml:58)
   - condition `steps.node_modules.outputs.cache-hit != 'true'` can't be checked locally; assumed true
3. lint: `node ./scripts/tasks/eslint` (shared_lint.yml:60)

17 other PR jobs have no lint or test step and are left out.
