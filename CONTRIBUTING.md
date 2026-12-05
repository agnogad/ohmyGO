# Contributing to ohmyGO

Thanks for helping! Anyone from the community can open a pull request, no permission needed.

## Quick start

```bash
git clone https://github.com/boracomet/ohmyGO.git
cd ohmyGO
go test ./...
go run ./cmd/ohmygo gate --cwd .
```

`gate` must not report `fail`. Missing optional tools (`golangci-lint`, `govulncheck`) show up as `degraded`, which is fine locally; install them to match CI.

## Where to start

- Pick an item from the [ROADMAP](ROADMAP.md), or fix a bug you found.
- For anything bigger than a small fix, open an issue first so we can agree on the approach.
- Comment on the issue or open a draft PR so work is not duplicated.

## Guidelines

- **Zero third-party dependencies** in the CLI (stdlib only). Opt-in features may be discussed.
- Every new audit rule needs: a rule ID in `audit.Rules`, a test that fires it, a test showing the exemption, and a line in the README rule list.
- Keep output stable: `--json` fields are an API for agents; add fields, do not rename them.
- Exit codes: `0` clean, `2` blocking issue or failure.
- Run `gofmt`, `go vet ./...`, `go test -race ./...` and `golangci-lint run ./...` before pushing.
- Docs and skill text under `skills/ohmygo/` are embedded into the binary; rebuild after editing them.

## Pull requests

Small, focused PRs with a clear description and tests are merged fastest. By contributing you agree your work is released under the MIT License.
