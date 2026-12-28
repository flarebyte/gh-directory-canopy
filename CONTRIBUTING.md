# Contributing

See the [README](README.md) for installation and usage and the [technical design](TECHNICAL_DESIGN.md) for the repository layout.

Use Git, Go 1.24.1 or newer, Python 3, and GitHub CLI with the Flarebyte extension. Run `go run ./cmd/gh-directory-canopy --help` from the repository root to try this checkout.

Install Bun to exercise the mixed Python and TypeScript E2E case. CI and the manual release workflow pin Bun 1.3.6. For a local check, run the following from the repository root.

```sh
gh flarebyte config validate
go vet ./...
gh flarebyte lint
gh flarebyte test
gh flarebyte cov
gh flarebyte e2e
gh flarebyte build --target linux-amd64
```

CI and manual release verification enforce a 90% Go statement coverage minimum. The [CI workflow](.github/workflows/ci.yml) also runs Go vet, the Go and Python E2E suites, and all configured builds. It installs the Linux binary as a local GitHub CLI extension and verifies dispatch. The [manual release workflow](.github/workflows/release.yml) takes its version from `release.version` in `.gh-flarebyte.cue` and builds from the default branch.

Run `./ready.sh` from a feature branch before opening a PR. Use `gh flarebyte meta` after source changes to refresh Thoth metadata.

After refreshing shared files with `gh arrow sync`, run `chmod 755 ready.sh` to restore the script's executable bit.

## Design specs

Record specs in [doc/design-meta](doc/design-meta/AGENTS.md). With `flyb` on your PATH, regenerate the design report from the repository root.

```sh
gh flarebyte doc
```

Review the generated Markdown alongside its source changes.
