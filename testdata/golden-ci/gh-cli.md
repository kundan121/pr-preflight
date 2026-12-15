# pr-preflight ci: gh-cli

4 jobs run lint or test commands on pull requests. 7 steps would run in Docker with `check --run`; 1 can't run locally.

## go.yml / build

Image `golang:latest`, from setup-go go.mod (.github/workflows/go.yml:23).
Note: matrix: only the first combination (os=ubuntu-latest).

1. setup: `go mod download` (go.yml:28)
2. test: `go test -count=1 -race -tags=integration ./...` (go.yml:33)

## go.yml / integration-tests

Image `golang:latest`, from setup-go go.mod (.github/workflows/go.yml:56).
Note: matrix: only the first combination (os=ubuntu-latest).

1. build: `make` (go.yml:61)
   - env GH_TOKEN not set (it uses ${{ github.token }})
2. test: `./test/integration/attestation-cmd/run-all-tests.sh "ubuntu-latest"` (go.yml:64)
   - env GH_TOKEN not set (it uses ${{ github.token }})

## lint.yml / lint

Image `golang:latest`, from setup-go go-version-file go.mod (.github/workflows/lint.yml:34).

1. other: `go mod tidy -diff` (+1 lines) (lint.yml:39)
2. not run (GitHub action; runs only on GitHub): `golangci/golangci-lint-action` (lint.yml:44)
3. lint: `export GOROOT=$(go env GOROOT)` (+2 lines) (lint.yml:55)

## lint.yml / govulncheck

Image `golang:latest`, from setup-go go-version-file go.mod (.github/workflows/lint.yml:68).

1. lint: `govulncheck_version=$(grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' .github/govulncheck-version)` (+1 lines) (lint.yml:78)

1 other PR jobs have no lint or test step and are left out.
