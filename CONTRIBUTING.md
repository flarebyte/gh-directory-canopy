# Contributing

See the [README](README.md) for installation and usage and the [technical design](TECHNICAL_DESIGN.md) for the repository layout.

Use Go 1.24.1 or newer, Python 3, and GitHub CLI with the Flarebyte extension. Run these checks from the repository root.

Install Bun to exercise the mixed Python and TypeScript E2E case. CI and the manual release workflow pin Bun 1.3.6.

```sh
gh flarebyte config validate
gh flarebyte lint
gh flarebyte test
gh flarebyte e2e
gh flarebyte build --target linux-amd64
```

Run `./ready.sh` from a feature branch before opening a PR. Use `gh flarebyte meta` after source changes to refresh Thoth metadata.

After refreshing shared files with `gh arrow sync`, run `chmod 755 ready.sh` to restore the script's executable bit.

## Design specs

Record specs in [doc/design-meta](doc/design-meta/AGENTS.md). With `flyb` on your PATH, regenerate the design report from the repository root.

```sh
gh flarebyte doc
```

Review the generated Markdown alongside its source changes.
