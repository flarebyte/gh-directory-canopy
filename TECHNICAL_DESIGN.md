# Technical design

The Go entry point at `cmd/gh-directory-canopy` handles command-line arguments and routes help to stdout and usage errors to stderr. Its argument handler returns an exit code to the executable. Directory reference commands and their storage format are future design work.

The [design report](doc/design/design.md) records the specification and open questions. Its sources live in [doc/design-meta](doc/design-meta/AGENTS.md).

The Python smoke tests in `e2e/test_directory_canopy.py` build the extension and invoke it as a subprocess. Repository convention checks in `e2e/repo_organisation` and the Thoth pipelines are synced from Baldrick Reserve through `sync.gh-arrow.cue`.

`.gh-flarebyte.cue` configures build targets, tests and releases. Its `release.version` field supplies the release version. See [CONTRIBUTING.md](CONTRIBUTING.md) for verification commands.
