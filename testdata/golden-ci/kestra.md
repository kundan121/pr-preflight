# pr-preflight ci: kestra

6 jobs run lint or test commands on pull requests. 13 steps would run in Docker with `check --run`; 8 can't run locally.

## helm-unittest.yml / test

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `azure/setup-helm` (helm-unittest.yml:26)
2. setup: `helm plugin install https://github.com/helm-unittest/helm-unittest.git --version v1.2.1` (helm-unittest.yml:31)
3. test: `helm unittest charts/kestra` (helm-unittest.yml:34)

## pull-request.yml / trigger-ee

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `actions/create-github-app-token` (pull-request.yml:32)
   - condition `${{ github.event_name == 'pull_request' && github.event.pull_request.head.repo.fork == false && env.GH_BOT_CLIENT_ID != '' }}` can't be checked locally; assumed true
2. not run (local action; composite actions aren't run): `./.github/actions/ee-compile-check` (pull-request.yml:46)
   - condition `${{ github.event_name == 'pull_request' && github.event.pull_request.number != '' && github.event.pull_request.head.repo.fork == false && env.GH_BOT_CLIENT_ID != '' }}` can't be checked locally; assumed true
3. not run (GitHub action; runs only on GitHub): `peter-evans/repository-dispatch` (pull-request.yml:60)
   - condition `${{ github.event_name == 'pull_request' && github.event.pull_request.number != '' && github.event.pull_request.head.repo.fork == false && env.GH_BOT_CLIENT_ID != '' }}` can't be checked locally; assumed true

## pull-request.yml / translations

Image `node:lts`, from setup-node node-version-file ui/.nvmrc (.github/workflows/pull-request.yml:269).
Note: job condition `always() && (needs.file-changes.outputs.translations == 'true' || needs.file-changes.outputs.ui == 'true')` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `actions/create-github-app-token` (pull-request.yml:276)
   - condition `github.event.pull_request.head.repo.fork == false && env.GH_BOT_CLIENT_ID != ''` can't be checked locally; assumed true
2. not run (calls the GitHub API): `for candidate in "$HEAD_REF" "$BASE_REF" develop; do` (+7 lines) (pull-request.yml:289)
   - condition `steps.ee-token.outputs.token != ''` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
   - env GH_TOKEN not set (it uses ${{ steps.ee-token.outputs.token }})
   - env HEAD_REF not set (it uses ${{ github.head_ref }})
3. lint: `if [ -d kestra-ee/ui-ee/src ]; then` (+4 lines) (pull-request.yml:322)
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
4. other: `mkdir -p "$RUNNER_TEMP/translations-report"` (+1 lines) (pull-request.yml:332)
   - env FORK not set (it uses ${{ github.event.pull_request.head.repo.fork }})
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
   - env OUTCOME not set (it uses ${{ steps.check.outcome }})
   - env PR_NUMBER not set (it uses ${{ github.event.pull_request.number }})
5. lint: `exit 1` (pull-request.yml:350)
   - condition `steps.check.outcome == 'failure'` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})

## pull-request.yml / plumage

Image `node:lts`, from setup-node node-version-file ui/.nvmrc (.github/workflows/pull-request.yml:387).
Note: job condition `needs.file-changes.outputs.ui-plumage == 'true'` can't be checked locally; assumed true.

1. setup: `npm ci` in `ui` (pull-request.yml:393)
2. test: `npm run test --workspace @kestra-io/plumage` in `ui` (pull-request.yml:396)

## pull-request.yml / ee-frontend-types

Image `node:lts`, from setup-node node-version-file kestra/ui/.nvmrc (.github/workflows/pull-request.yml:464).
Note: job condition `needs.file-changes.outputs.ui == 'true' && github.event.pull_request.head.repo.fork == false` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `actions/create-github-app-token` (pull-request.yml:414)
2. not run (calls the GitHub API): `for candidate in "$HEAD_REF" "$BASE_REF" develop; do` (+7 lines) (pull-request.yml:433)
   - condition `steps.ee-token.outputs.token != ''` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
   - env GH_TOKEN not set (it uses ${{ steps.ee-token.outputs.token }})
   - env HEAD_REF not set (it uses ${{ github.head_ref }})
3. setup: `npm ci` in `kestra/ui` (pull-request.yml:475)
   - condition `steps.ee-token.outputs.token != ''` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
4. setup: `npm ci` in `kestra-ee/ui-ee` (pull-request.yml:480)
   - condition `steps.ee-token.outputs.token != ''` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})
5. lint: `npm run check:types` in `kestra-ee/ui-ee` (pull-request.yml:485)
   - condition `steps.ee-token.outputs.token != ''` can't be checked locally; assumed true
   - env GH_BOT_CLIENT_ID not set (it uses ${{ secrets.GH_BOT_CLIENT_ID }})

## pull-request.yml / e2e-checks

Image `node:24`, from setup-node node-version 24.x (.github/workflows/pull-request.yml:499).
Note: job condition `needs.file-changes.outputs.e2e == 'true'` can't be checked locally; assumed true.

1. setup: `npm ci` in `e2e` (pull-request.yml:507)
2. lint: `npm run check:types` in `e2e` (pull-request.yml:510)
3. lint: `npm run test:lint` in `e2e` (pull-request.yml:513)

## Jobs that can't run locally

- pull-request.yml / frontend (pull-request.yml:354): calls the reusable workflow kestra-io/actions/.github/workflows/kestra-oss-frontend-tests.yml@main, which isn't followed
- pull-request.yml / design-system-frontend (pull-request.yml:362): calls the reusable workflow kestra-io/actions/.github/workflows/kestra-oss-designsystem-tests.yml@main, which isn't followed
- pull-request.yml / backend (pull-request.yml:516): calls the reusable workflow kestra-io/actions/.github/workflows/kestra-oss-backend-tests.yml@main, which isn't followed
- pull-request.yml / e2e-tests (pull-request.yml:544): calls the reusable workflow kestra-io/actions/.github/workflows/kestra-oss-e2e-tests.yml@main, which isn't followed

9 other PR jobs have no lint or test step and are left out.
