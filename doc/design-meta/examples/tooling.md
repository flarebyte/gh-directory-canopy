### Rule values

`values` passes named settings to every script in a rule. The example uses
`requiredPath: "src/modules/api/user.ts"` for a specific file,
`minSelectedFiles: 2` for a minimum file-count threshold,
`allowedExtensions: [".ts", ".tsx"]` for a list of extensions, and
`requireLowercase: true` for a toggle.

A validator defines which keys it uses and what they mean. For example, a
file-count validator would require `minSelectedFiles` to be a non-negative
integer. Canopy passes the number `2` as a JSON number and preserves the order
of string arrays. An omitted `values` block yields `{}`.

### Runtime and test alignment

Use the same tooling conventions as `gh flarebyte script` and `gh flarebyte e2e`. Canopy invokes the runtime directly to deliver the JSON request on stdin and capture the response. A script without a dependency block uses the installed runtime. For dependencies, use the same locked project and dependency root as the Flarebyte suite when the script tests share its packages. Keep Bun entry points in the Bun project when using an isolated dependency root so imports resolve from its installed dependencies.

Continue to run integration tests with `gh flarebyte e2e`. Its Python mode discovers `test_*.py` with unittest and its Bun mode runs `bun test` with a JUnit reporter. A suite can invoke the Canopy CLI or replay JSON fixtures against rule scripts. Select the test suite's runtime in `.gh-flarebyte.cue` independently of the per-script runtime in `.gh-directory-canopy.cue`. A Python suite can exercise a rule that launches both runtimes.

For example, when the Python validator and its integration tests share a locked uv project at the repository root, set `dependencies: {manager: "uv", root: "."}` on the Canopy script entry. Use the same dependency block in the Flarebyte suite.

```cue
e2e: {
	runtime: "python3"
	root: "e2e"
	dependencies: {manager: "uv", root: "."}
}
```

For a Bun suite, use `runtime: "bun"` and `dependencies: {manager: "bun", root: "."}` when the repository root has the Bun project and lockfile.

### Reporting alignment

Flarebyte normalizes the test frameworks' native reports into per-test outcomes and a terminal summary. Canopy uses the same `test` and `action` keys as Flarebyte's Python E2E events, with optional diagnostic details. Scripts supply check results and Canopy computes the totals and formats the output. Canopy attributes failures using the configured script name, including when a script fails to start or return JSON. An empty check list contributes zero tests and passes if the script completed successfully.

Text mode uses the Flarebyte `devOutput` settings and symbols. When color is enabled, passing checks show a green `✓` and failing checks show a red `✗`. The summary colors `PASS` green and `FAIL` red. Skipped checks use an uncolored `↷`. `color: "auto"` follows the terminal and `NO_COLOR` disables color. The symbols and status words are also present in uncolored text. Example summary when a check fails:

```text
LINT FAIL duration=42ms tests=2 failed=1 skipped=0 errors=0
FAILED:
- api-source / required-path (script/check_required_path.py) / required-path
  Expected src/modules/api/user.ts among the selected files.
```

Set `devOutput.format: "json"` for machine-readable output. This is a Canopy setting. It includes all check results regardless of `style`, `color`, or `showPassed`.

### Script commands and version pins

Canopy uses the JSON `command` field to distinguish help, values validation,
and a full run. Help can describe the current contract even if the CUE entry
pins an older version. Validate and run both require an exact version match
and use the same values validator. Validate needs no candidate files. A run
with invalid values stops before any checks and returns the same structured
issues as validate.

For example, version 2 of the Python sample takes `requiredPath`. When the
configuration still pins version 1, the script reports the mismatch and advises
renaming `values.path` to `values.requiredPath` before changing the version pin.
Then run `gh directory-canopy validate api-source` to check the updated values.
Version numbers describe the script's configuration contract independently of
the Directory Canopy release version.

### Detailed report files

A script can include `reports: ["reports/canopy/api-source/required-path.json"]`
in its run or validate response after writing the file. Canopy lists these
paths under the script that produced them. For example:

```text
Report: api-source / required-path — reports/canopy/api-source/required-path.json
```

The paths are relative to the project root. Scripts choose the report's format
and contents. Check results and validation issues still appear in the command
output, so opening a report is optional.

### Script timeouts

`scriptTimeoutSeconds` defaults to 30 for the project. An entry can set
`timeoutSeconds` to override it. In the example configuration, the Python
script inherits 30 seconds and the Bun script gets 60 seconds. Each `help`,
`validate`, or `run` invocation gets its own deadline. A timeout is reported
as a script execution error, and remaining scripts still run.
