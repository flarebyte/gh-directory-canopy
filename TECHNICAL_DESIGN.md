# Technical design

The Go entry point at `cmd/gh-directory-canopy` hands off to `internal/canopy`. Canopy resolves the project root, validates the CUE configuration, and renders `describe` and `filter` output. File discovery uses Git and applies the filters with Go's standard library. Script execution is future work.

The [design report](doc/design/design.md) records the specification and open questions. Its sources live in [doc/design-meta](doc/design-meta/AGENTS.md).

The Python smoke tests in `e2e/test_directory_canopy.py` build the extension and invoke it as a subprocess. Repository convention checks in `e2e/repo_organisation` and the Thoth pipelines are synced from Baldrick Reserve through `sync.gh-arrow.cue`.

`.gh-flarebyte.cue` configures build targets, tests and releases. Its `release.version` field supplies the release version. See [CONTRIBUTING.md](CONTRIBUTING.md) for verification commands.
