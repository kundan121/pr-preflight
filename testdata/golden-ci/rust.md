# pr-preflight ci: rust

1 job runs lint or test commands on pull requests. 1 steps would run in Docker with `check --run`; 0 can't run locally.

## ci.yml / calculate_matrix

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. test: `cd src/ci/citool` (+1 lines) (ci.yml:58)
   - condition `${{ github.ref == 'refs/heads/automation/bors/auto' }}` can't be checked locally; assumed true
   - env TOOLSTATE_REPO_ACCESS_TOKEN not set (it uses ${{ secrets.TOOLSTATE_REPO_ACCESS_TOKEN }})

2 other PR jobs have no lint or test step and are left out.
