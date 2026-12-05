# Roadmap

ohmyGO is young. This is what works today and what is still open. **Pull requests are very welcome**: pick any item, open an issue or a draft PR to say you are on it, and see [CONTRIBUTING.md](CONTRIBUTING.md).

## Shipped (v0.1)

- Single-binary CLI: `new`, `doctor`, `init`, `audit`, `clean`, `gate`, `install`
- `go/ast` audit with 15 rules, score, waivers, `--exclude`, `.gitignore` directory skipping
- Embedded agent skill for Claude Code, Codex, Gemini CLI, Cursor, OpenCode
- Blueprints: `cli`, `lib`, `service`, `workspace`

## Next (small, good first issues)

- [ ] `audit`: `--format sarif` / GitHub annotations output for CI
- [ ] `audit`: per-rule enable/disable and severity overrides in `.ohmygo/project.json`
- [ ] `audit`: `--changed` mode that only scans files touched in the git diff
- [ ] `gate`: run steps in parallel where they do not conflict (vet, lint, vuln)
- [ ] `gate`: install-hint output for missing tools (`go install ...` one-liners)
- [ ] `init`: detect an existing `.golangci.yml` v1 and offer a v2 migration (`golangci-lint migrate`)
- [ ] `doctor`: check `GOPROXY`, `GOSUMDB`, `GOPRIVATE` consistency
- [ ] Release automation: GoReleaser, prebuilt binaries, Homebrew tap, `v0.1.0` tag
- [ ] Tests for `doctor`, `gate`, `init`, `clean`, `install` packages

## Later (larger work)

- [ ] **Type-aware audit** using `golang.org/x/tools/go/packages` (needs a dependency, so it would be an opt-in `--typed` mode): exact dropped-error detection, copied-lock detection, real goroutine-leak analysis
- [ ] **Cache layer**: content-addressed shared build cache across worktrees, `GOCACHEPROG` integration, size-bounded `GOCACHE` with LRU eviction
- [ ] **Multi-module / `go.work` aware** audit and gate (per-module reports)
- [ ] **Fast inner loop**: built-in watch mode (`ohmygo watch`) running vet + affected tests on save
- [ ] **Mutation testing** wrapper (`gremlins`) with a score in the gate
- [ ] **Verified porting**: a `port` command that records parity checks (golden files, differential tests) between a legacy implementation and the Go port
- [ ] More blueprints: gRPC service, TUI (`bubbletea`), WASM, library with generics
- [ ] Windows and Linux CI matrix for the CLI itself, plus Windows path handling review
- [ ] Skill packaging for more agents and a plugin manifest for Claude Code marketplaces
- [ ] Localized docs (Turkish first)

## How to propose something new

Open an issue with: the problem, who hits it (human or agent), and what the CLI output or exit code should look like. Keep the zero-third-party-dependency rule unless the feature is explicitly opt-in.
