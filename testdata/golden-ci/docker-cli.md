# pr-preflight ci: docker-cli

5 jobs run lint or test commands on pull requests. 3 steps would run in Docker with `check --run`; 5 can't run locally.

## e2e.yml / tests

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: matrix: only the first combination (base=alpine, engine-version=master, target=local).

1. not run (needs Docker inside the container): `if [ ! -f /etc/docker/daemon.json ]; then` (+12 lines) (e2e.yml:55)
2. not run (GitHub action; runs only on GitHub): `docker/setup-buildx-action` (e2e.yml:71)
3. test: `make -f docker.Makefile test-e2e-local` (e2e.yml:74)

## test.yml / ctn

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `docker/setup-buildx-action` (test.yml:35)
2. not run (GitHub action; runs only on GitHub): `docker/bake-action` (test.yml:38)

## validate-pr.yml / check-changelog

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. lint: `block=$(echo -n "$PR_BODY" | tr -d '\r' | awk '/^```markdown changelog$/{flag=1;next}/^```$/{flag=0}flag')` (+22 lines) (validate-pr.yml:42)
   - env HAS_IMPACT_LABEL not set (it uses ${{ contains(join(github.event.pull_request.labels.*.name, ','), 'impact/') }})
   - env PR_BODY not set (it uses ${{ github.event.pull_request.body }})

## validate-pr.yml / check-pr-branch

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. lint: `[[ "$PR_TITLE" =~ ^\[([0-9]*\.)[^]]*\] ]] && branch="${BASH_REMATCH[1]}"` (+7 lines) (validate-pr.yml:81)
   - env PR_TITLE not set (it uses ${{ github.event.pull_request.title }})

## validate.yml / validate-gocompat

Image `golang:1.27.5`, from setup-go go-version 1.27.5 (.github/workflows/validate.yml:101).

1. not run (shell script --return --quiet --command "bash {0}" isn't supported): `make -C ./internal/gocompat verify` (validate.yml:107)

## Jobs that can't run locally

- test.yml / host (test.yml:49): runs on macos-15

13 other PR jobs have no lint or test step and are left out.
