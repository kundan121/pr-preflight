# pr-preflight ci: magnitude

3 jobs run lint or test commands on pull requests. 29 steps would run in Docker with `check --run`; 1 can't run locally.

## desktop-native.yml / linux-native-ownership

Image `node:24`, from setup-node node-version 24 (.github/workflows/desktop-native.yml:176).
Note: matrix: only the first combination (os=ubuntu-22.04, runner=blacksmith-8vcpu-ubuntu-2204).
Note: also sets up Bun; it isn't in the image.

1. setup: `sudo apt-get update` (+6 lines) (desktop-native.yml:182)
2. build: `bun install --frozen-lockfile --ignore-scripts` (+2 lines) (desktop-native.yml:191)
3. test: `systemctl --user show-environment > /dev/null` (+2 lines) in `packages/daemon-management` (desktop-native.yml:196)
4. lint: `bunx --bun vitest run scripts/build/installation-progress.test.ts scripts/build/linux-installation-script.test.ts scripts/build/install-question.test.ts` in `packages/release` (desktop-native.yml:205)
5. test: `bunx --bun vitest run src/process-groups/exact-process.test.ts src/process-groups/exact-process-linux.test.ts` in `packages/utils` (desktop-native.yml:208)
6. build: `bun run --cwd desktop build` (+16 lines) (desktop-native.yml:211)
7. test: `sudo apt-get install -y --no-install-recommends /tmp/magnitude-desktop-ci/installers/*.deb` (+3 lines) (desktop-native.yml:230)

## integrations.yml / integrations

Image `oven/bun:1.4.2`, from setup-bun bun-version 1.4.2 (.github/workflows/integrations.yml:30).
Note: also sets up Node.js; it isn't in the image.

1. setup: `bun install --frozen-lockfile` (integrations.yml:36)
2. setup: `npm install --global npm@11.6.2` (integrations.yml:37)
3. lint: `bun run --cwd packages/version typecheck` (integrations.yml:38)
4. test: `bun run --cwd packages/version test` (integrations.yml:39)
5. lint: `bun run --cwd packages/release typecheck` (integrations.yml:40)
6. lint: `bun scripts/check-sdk-boundary.ts` (integrations.yml:41)
7. build: `bun packages/daemon-management/scripts/build-native.ts` (integrations.yml:42)
8. test: `bunx --bun vitest run packages/sdk packages/daemon-management packages/release packages/acn-protocol` (integrations.yml:43)
9. other: `bun packages/release/scripts/prepare-release.ts` (integrations.yml:45)
   - env GITHUB_TOKEN not set (it uses ${{ secrets.GITHUB_TOKEN }})
10. test: `bunx --bun vitest run src/harness-connections src/commands` in `cli` (integrations.yml:48)

## release-checks.yml / static

Image `oven/bun:1.4.2`, from setup-bun bun-version 1.4.2 (.github/workflows/release-checks.yml:66).
Note: job condition `${{ !inputs.macos_cpu_artifact_run_id }}` can't be checked locally; assumed true.
Note: also sets up Node.js; it isn't in the image.
Note: also sets up Rust; it isn't in the image.

1. not run (local action; composite actions aren't run): `./.github/actions/build-cache` (release-checks.yml:75)
2. setup: `npm install --global "npm@${NPM_VERSION}"` (release-checks.yml:79)
3. setup: `bun install --frozen-lockfile` (release-checks.yml:80)
4. lint: `bun run icn:check-generated` (release-checks.yml:81)
5. lint: `bun run --cwd packages/icn-protocol typecheck` (release-checks.yml:82)
6. test: `bun run --cwd packages/icn-protocol test` (release-checks.yml:83)
7. lint: `bun run --cwd packages/release typecheck` (release-checks.yml:84)
8. lint: `bun run --cwd cli typecheck` (release-checks.yml:85)
9. lint: `bun run --cwd packages/sdk typecheck` (release-checks.yml:86)
10. lint: `bun run --cwd packages/icn typecheck` (release-checks.yml:87)
11. other: `bun run --cwd packages/ripgrep prepare` (release-checks.yml:88)
12. lint: `bun run --cwd packages/acn typecheck` (release-checks.yml:89)
13. lint: `bunx tsc -p scripts/tsconfig.release.json` (release-checks.yml:90)

## Jobs that can't run locally

- desktop-native.yml / macos-update-primitives (desktop-native.yml:56): runs on blacksmith-12vcpu-macos-15
- desktop-native.yml / macos-signed-installer (desktop-native.yml:97): runs on blacksmith-12vcpu-macos-15
- desktop-native.yml / windows-job-containment (desktop-native.yml:241): runs on blacksmith-8vcpu-windows-2025

3 other PR jobs have no lint or test step and are left out.
