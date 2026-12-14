# pr-preflight

Check a contribution against a repo's written rules before you open the PR.

Every project keeps its rules somewhere different: the target branch, DCO
sign-off, a CLA, changesets, an AI-use policy, "comment on the issue and wait
to be assigned", PR template sections, the exact lint commands CI runs. I kept
missing one of them. pr-preflight reads those files in a local clone and lists
the rules it found, each with the file and line it came from, then checks your
branch against the ones it can check automatically.

It doesn't decide whether your PR is any good. It only checks the rules the
maintainers wrote down.

**Status:** early work in progress. Nothing here is usable yet.

## Development

Everything runs in Docker:

```sh
docker build -f Dockerfile.dev -t pr-preflight-dev .
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev go test -race ./...
docker run --rm -v "$PWD":/src -w /src pr-preflight-dev golangci-lint run
```

## License

MIT. See [LICENSE](LICENSE).
