# pr-preflight ci: electron

1 job runs lint or test commands on pull requests. 0 steps would run in Docker with `check --run`; 1 can't run locally.

## check-nmv-version.yml / check-nmv-version

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `${{ needs.setup.outputs.has-build-args-change == 'true' }}` can't be checked locally; assumed true.

1. not run (calls the GitHub API): `set -euo pipefail` (+25 lines) (check-nmv-version.yml:48)
   - env GH_TOKEN not set (it uses ${{ github.token }})

## Jobs that can't run locally

- build.yml / lint (build.yml:144): calls the reusable workflow ./.github/workflows/pipeline-electron-lint.yml, which isn't followed
- build.yml / macos-gn-check (build.yml:306): calls the reusable workflow ./.github/workflows/pipeline-segment-electron-gn-check.yml, which isn't followed
- build.yml / linux-gn-check (build.yml:318): calls the reusable workflow ./.github/workflows/pipeline-segment-electron-gn-check.yml, which isn't followed
- build.yml / windows-gn-check (build.yml:332): calls the reusable workflow ./.github/workflows/pipeline-segment-electron-gn-check.yml, which isn't followed
- build.yml / test-linux-arm64-64k (build.yml:553): calls the reusable workflow ./.github/workflows/pipeline-segment-electron-test-64k.yml, which isn't followed

25 other PR jobs have no lint or test step and are left out.
