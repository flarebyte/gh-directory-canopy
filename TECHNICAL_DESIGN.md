# Technical design

The [Go entry point](cmd/gh-directory-canopy) hands off to [internal/canopy](internal/canopy) to find and validate the nearest project configuration. `describe` reads rule metadata. `filter` and `run` select files from the Git worktree and apply the configured filters with Go's standard library.

## Script execution

`script-help`, `validate`, and `run` launch configured entry points from the project root with the caller's permissions and inherited environment. A script version pins the expected contract for `validate` and `run`. Canopy sends a JSON request on stdin, decodes stdout as one response, and forwards script logs to stderr.

Python scripts use `python3` and TypeScript scripts use `bun`. An optional dependency block enables locked setup. For Python with uv, the dependency root needs `pyproject.toml` and `uv.lock`. For Bun, it needs `package.json` and `bun.lock`. Setup can fetch dependencies and write to the runtime's dependency directories.

If a required tool is missing from `PATH`, Canopy names it in the error and links to its installation instructions. Use `python3 --version`, `bun --version`, or `uv --version` to verify that the command is available. [Python downloads](https://www.python.org/downloads/) · [Bun installation](https://bun.com/docs/installation) · [uv installation](https://docs.astral.sh/uv/getting-started/installation/)

`scriptTimeoutSeconds` defaults to 30 and `timeoutSeconds` overrides it per script. The timeout starts after dependency setup and cancels the launched process. Scripts can start subprocesses that outlive that process.

## Output and verification

Canopy writes command results to stdout. Run reports preserve rule and script order and include failed checks, invalid values, and script execution errors. Script logs and top-level command errors go to stderr. Use `--format text` or `--format json` to override `devOutput.format` for a command. A successful command exits 0. Failed checks and execution errors exit 1. Invalid arguments, configuration, or validation values exit 2.

The [design report](doc/design/design.md) records the specification. Its sources live in [doc/design-meta](doc/design-meta/AGENTS.md).

The Python smoke tests in `e2e/test_directory_canopy.py` build the extension and invoke it as a subprocess. Repository convention checks in `e2e/repo_organisation` and the Thoth pipelines are synced from Baldrick Reserve through `sync.gh-arrow.cue`.

`.gh-flarebyte.cue` configures build targets, tests and releases. Its `release.version` field supplies the release version. See [CONTRIBUTING.md](CONTRIBUTING.md) for verification commands.
