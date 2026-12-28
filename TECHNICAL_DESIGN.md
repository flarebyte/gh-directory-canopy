# Technical design

The Go entry point at `cmd/gh-directory-canopy` hands off to `internal/canopy`. Canopy resolves the project root and validates the CUE configuration. File discovery uses Git and applies the filters with Go's standard library.

`script-help`, `validate`, and `run` launch the configured Python or Bun entry points from the project root. Canopy sends a JSON request on stdin, decodes stdout as one response, and forwards script logs to stderr. A timeout cancels the child runtime. Run reports preserve rule and script order and separate check failures, invalid settings, and execution errors.

The [design report](doc/design/design.md) records the specification and open questions. Its sources live in [doc/design-meta](doc/design-meta/AGENTS.md).

The Python smoke tests in `e2e/test_directory_canopy.py` build the extension and invoke it as a subprocess. Repository convention checks in `e2e/repo_organisation` and the Thoth pipelines are synced from Baldrick Reserve through `sync.gh-arrow.cue`.

`.gh-flarebyte.cue` configures build targets, tests and releases. Its `release.version` field supplies the release version. See [CONTRIBUTING.md](CONTRIBUTING.md) for verification commands.
