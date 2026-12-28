# Directory Canopy specification

Rule configuration, file selection, script execution, and validation reporting.

## Concept registry

### Specification concepts

#### Concept registry

| description | id | parent |
| --- | --- | --- |
| GitHub CLI extension interface | cli |  |
| Help and argument handling | cli.usage | cli |
| Reference of a project's directory structure | directory-reference |  |
| Root configuration and rule metadata | directory-reference.configuration | directory-reference |
| Rule selection over project-relative file paths | directory-reference.filtering | directory-reference |
| Rule execution and script runtime setup | directory-reference.execution | directory-reference |
| JSON request and result exchanged with scripts | directory-reference.protocol | directory-reference |
| Human and machine-readable validation reports | directory-reference.reporting | directory-reference |

## Open questions

### Directory reference

#### Open questions

| concept | id | question |
| --- | --- | --- |
| directory-reference | reference-commands | Which additional operations should the CLI expose beyond running validation rules? |
| directory-reference | reference-format | What reference data should the project persist separately from its rule configuration? |
| directory-reference | reference-output | Should the CLI expose a separate way to inspect matching files and rule metadata outside validation runs? |

## Project specification

### Requirements and current CLI behavior

#### CLI invocations

```bash
# Show usage (exit 0).
gh directory-canopy
gh directory-canopy --help
gh directory-canopy -h

# Exercise usage errors (exit 2).
gh directory-canopy unknown
gh directory-canopy --help extra

# Proposed validation commands.
gh directory-canopy run api-source
gh directory-canopy run --all

# Replay a captured request directly from a project checkout.
python3 script/check_required_path.py < request.json
bun --no-install run script/check_api_names.ts < request.json

# Run integration tests with the repository's configured Flarebyte runtime.
gh flarebyte e2e
```

#### Specifications

| concept | description | id | status |
| --- | --- | --- | --- |
| directory-reference | Maintain a reference of a project's directory structure. | project-purpose | goal |
| cli.usage | With no arguments or a single help flag (--help or -h) print usage to standard output and return exit status 0. | cli-help | implemented |
| cli.usage | For any other arguments print a usage error to standard error and return exit status 2. | cli-invalid-arguments | implemented |
| directory-reference.configuration | Read .gh-directory-canopy.cue from the project root alongside .gh-flarebyte.cue. | root-configuration | specified |
| directory-reference.configuration | Each rule has name, description, purpose, architecture_notes, and responsibilities. Use name to identify the rule, description to summarize its scope, purpose to explain why the files exist, architecture_notes to describe their architectural role, and responsibilities to list what they own. | rule-metadata | specified |
| directory-reference.filtering | Each rule independently selects candidate files through its optional filters. Directory filters match file ancestors. | rule-selection | specified |
| directory-reference.filtering | Match case-sensitive project-relative paths with forward slashes. | relative-paths | specified |
| directory-reference.filtering | Require a match in every non-empty include property. Any value in a property can satisfy it. An absent or empty include admits every candidate. | include-logic | specified |
| directory-reference.filtering | Reject a candidate when any value in any non-empty exclude property matches. Exclusion takes precedence over inclusion. | exclude-logic | specified |
| directory-reference.filtering | Use path.Ext and compare the final extension exactly, including its leading dot. An empty string matches paths without an extension as determined by path.Ext. | file-extensions | specified |
| directory-reference.filtering | Match each name pattern against path.Base using path.Match regardless of directory depth. | file-names | specified |
| directory-reference.filtering | Use strings.HasPrefix against the whole relative path. A prefix is a literal directory path ending in a forward slash and matches descendant files at any depth. | literal-prefixes | specified |
| directory-reference.filtering | Split the parent path into slash-separated components and use path.Match independently on each component. Root-level files have no parent components to match. | directory-components | specified |
| directory-reference.filtering | Use Go standard-library path.Match for globs, including *, ?, and character classes. Double stars have no recursive meaning. Brace expansion and pattern negation are unsupported. | glob-syntax | specified |
| directory-reference.filtering | Report invalid path.Match patterns and invalid directory prefixes as configuration errors before matching any paths. | invalid-filter | specified |
| directory-reference.execution | Run exactly one named rule with run <rule-name> or every rule with run --all. Rule names are unique and case-sensitive. Require exactly one selector. | run-selection | specified |
| directory-reference.execution | Run selected rules and their scripts in configuration order. Compute file matches once per rule and share the same request with each script. Run scripts even when the file list is empty. Continue after script failures and report every outcome. | run-order | specified |
| directory-reference.execution | Each rule has one or more scripts. A script has a non-empty name unique within its rule and a project-relative path. Runtime and dependencies are optional. Rule values are an optional map with string keys shared by the rule's scripts. | script-configuration | specified |
| directory-reference.execution | Resolve entry points and dependency roots within the project after following symlinks. Require regular script files with .py for python3 or .ts, .mts, .cts, or .tsx for bun. Execute directly with the project root as the working directory. | script-paths | specified |
| directory-reference.execution | Default to python3. For uv dependencies require pyproject.toml and uv.lock, run uv sync --locked at the dependency root, and execute with uv run --project <root> --no-sync python3 <script> from the project root. | python-runtime | specified |
| directory-reference.execution | For bun dependencies require package.json and bun.lock, run bun install --frozen-lockfile --ignore-scripts at the dependency root, and invoke bun --no-install run <script> from the project root. | bun-runtime | specified |
| directory-reference.protocol | Write one UTF-8 JSON object to standard input and close it. Send rule metadata, sorted unique project-relative file paths, and values. Send empty arrays and objects when there are no matches or configured values. | script-request | specified |
| directory-reference.protocol | Read exactly one UTF-8 JSON result object from standard output. Scripts report each check using test and action (pass, fail, or skip). A failing check requires a message and may include a project-relative file and one-based line and column. | script-result | specified |
| directory-reference.protocol | A script exits zero after emitting a valid result, including when checks fail. Nonzero exit, missing or malformed JSON, or an invalid result is an execution error. Standard error is reserved for logs and runtime diagnostics. | script-exit | specified |
| directory-reference.reporting | Derive script and run status from the check actions and execution errors. Exit 0 when no check fails and no execution error occurs, 1 for failed checks or execution errors, and 2 for invalid invocation or configuration. | report-status | specified |
| directory-reference.reporting | Default to text using Flarebyte-style LINT PASS or LINT FAIL summaries with duration and test totals. per_test adds pass, fail, and skip rows. showPassed hides passing detail and summaries. Identify each failed check or execution error by rule and configured script name. Keep the script path and diagnostic details visible in both styles. | report-text | specified |
| directory-reference.reporting | With devOutput.format set to json, emit one aggregate result on standard output with rule names, configured script names and paths, checks, and execution errors. Include every check and suppress terminal formatting. Send runtime logs and command errors to standard error. | report-json | specified |
| directory-reference.protocol | Allow strings, arrays of strings (including empty arrays), finite JSON numbers, and booleans. Preserve types from CUE to JSON without coercion. Reject null, nested objects, and arrays containing non-string values. | rule-value-types | specified |
| directory-reference.protocol | Each script defines the meaning and constraints of the keys it uses. Canopy validates the shared value types before execution. | rule-value-validation | specified |

## Rule configuration and file selection

### Example inputs and matching output

#### Candidate paths and expected rule matches

| matching_rules | path | reason |
| --- | --- | --- |
| api-source | src/modules/api/user.ts | Matches all three API inclusion properties. |
| api-source | lib/api/view.tsx | Matches the alternate extension and prefix. |
|  | src/api/users/user.test.ts | Excluded by filename even though all inclusions match. |
|  | src/generated/api/user.ts | Excluded by the generated parent component. |
|  | src/api.ts | The basename is never part of a directory match. |
|  | src-backup/api/user.ts | The literal src/ prefix does not match. |
|  | src/api/user.TS | Extension comparison is case-sensitive. |
|  | src/api/archive.tar.gz | The final extension is .gz. |
| build-files | Makefile | An extensionless filename at the root matches by basename. |
| build-files | tools/Makefile | The same basename matches at a different depth. |

#### How to read the example

The candidate paths are the inputs to both example rules. The matching_rules column shows which rules select each path. An empty cell means neither rule selects it. Canopy supplies the paths selected by a rule in the files field of each of its script requests.

### Project-root configuration

#### .gh-directory-canopy.cue example

```cue
// Example project-root configuration.
devOutput: {
	format:     "text"
	color:      "auto"
	style:      "summary"
	showPassed: true
}

rules: [{
	name:               "api-source"
	description:        "TypeScript API source under src/ and lib/."
	purpose:            "Keep request handling easy to locate."
	architecture_notes: "API modules translate requests into application calls."
	responsibilities: [
		"Parse incoming requests.",
		"Map application results to responses.",
	]
	values: {
		requiredPath:     "src/modules/api/user.ts"
		minSelectedFiles: 2
		allowedExtensions: [".ts", ".tsx"]
		requireLowercase: true
	}
	scripts: [{
		name: "required-path"
		path: "script/check_required_path.py"
	}, {
		name:    "api-filenames"
		path:    "script/check_api_names.ts"
		runtime: "bun"
	}]
	filters: {
		include: {
			extensions: [".ts", ".tsx"]
			pathPrefixes: ["src/", "lib/"]
			directories: ["api"]
		}
		exclude: {
			names: ["*.test.ts"]
			directories: ["*generated*"]
		}
	}
}, {
	name:               "build-files"
	description:        "Makefiles at any directory depth."
	purpose:            "Document the build entry point."
	architecture_notes: "Makefiles define developer commands for their directories."
	responsibilities: ["Provide the build targets."]
	values: {
		requiredPath: "Makefile"
	}
	scripts: [{
		name: "required-path"
		path: "script/check_required_path.py"
	}]
	filters: {
		include: {
			names: ["Makefile"]
			extensions: [""]
		}
	}
}]
```

#### Configuration fields

```ts
// Type reference for the CUE configuration. The runtime configuration is CUE.
export interface CanopyConfiguration {
  rules: CanopyRule[];
  devOutput?: DevOutput;
}

export interface RuleMetadata {
  name: string;
  description: string;
  purpose: string;
  architecture_notes: string;
  responsibilities: string[];
}

export interface CanopyRule extends RuleMetadata {
  filters?: FileFilters;
  values?: RuleValues;
  scripts: [RuleScript, ...RuleScript[]];
}

export type RuleValue = string | string[] | number | boolean;
export type RuleValues = Record<string, RuleValue>;

export type RuleScript =
  | { name: string; path: string; runtime?: "python3"; dependencies?: { manager: "uv"; root: string } }
  | { name: string; path: string; runtime: "bun"; dependencies?: { manager: "bun"; root: string } };

export interface DevOutput {
  format?: "text" | "json"; // Default: text.
  color?: "auto" | "true" | "false" | boolean; // Default: auto. NO_COLOR takes precedence.
  style?: "summary" | "per_test"; // Default: summary.
  showPassed?: boolean; // Default: true.
}

export interface FileFilters {
  // Every non-empty property must match. Values within a property use OR.
  include?: FileFilter;
  // Any matching value in any property rejects the file.
  exclude?: FileFilter;
}

export interface FileFilter {
  extensions?: string[]; // Exact path.Ext values, such as ".ts" or "".
  names?: string[]; // path.Match patterns over path.Base.
  pathPrefixes?: string[]; // Literal directory prefixes ending in "/".
  directories?: string[]; // path.Match patterns over individual parent components.
}
```

## Rule execution and reporting

### Example validators

#### Bun API filename validator

```ts
import { basename } from "node:path";
import type { CheckResult, ScriptRequest, ScriptResponse } from "../script-protocol";

const request: ScriptRequest = await Bun.stdin.json();
const checks = request.files.map((file): CheckResult => {
  const test = `lowercase-api-name:${file}`;
  const name = basename(file);
  if (name === name.toLowerCase()) return { test, action: "pass" };
  return {
    test,
    action: "fail",
    message: "Use a lowercase API filename.",
    location: { file },
  };
});
const response: ScriptResponse = { checks };
console.log(JSON.stringify(response));
```

#### Python required-path validator

```python
"""Check that the rule's configured path appears in its selected files."""

import json
import sys

request = json.load(sys.stdin)
required = request["values"]["requiredPath"]
result = {"test": "required-path", "action": "pass"}
if required not in request["files"]:
    result["action"] = "fail"
    result["message"] = f"Expected {required} among the selected files."

json.dump({"checks": [result]}, sys.stdout)
sys.stdout.write("\n")
```

### Flarebyte tooling conventions

#### Runtime and output conventions

```markdown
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

Text mode uses the Flarebyte `devOutput` settings and symbols. `color: "auto"` follows the terminal and `NO_COLOR` disables color. Example summary when a check fails:

```text
LINT FAIL duration=42ms tests=2 failed=1 skipped=0 errors=0
FAILED:
- api-source / required-path (script/check_required_path.py) / required-path
  Expected src/modules/api/user.ts among the selected files.
```

Set `devOutput.format: "json"` for machine-readable output. This is a Canopy setting. It includes all check results regardless of `style`, `color`, or `showPassed`.
```

### Script protocol and result examples

#### Script request, responses, and aggregate JSON report

```ts
import type { RuleMetadata, RuleValues } from "./configuration";

export interface ScriptRequest {
  rule: RuleMetadata;
  files: string[];
  values: RuleValues;
}

export interface CheckLocation {
  file: string;
  line?: number;
  column?: number; // Requires line. Both coordinates are positive integers.
}

export type CheckResult =
  | { test: string; action: "pass" | "skip"; message?: string; location?: CheckLocation }
  | { test: string; action: "fail"; message: string; location?: CheckLocation };

export interface ScriptResponse {
  checks: CheckResult[]; // Use [] when there are no checks to report.
}

export interface RunReport {
  status: "pass" | "fail";
  durationMs: number;
  tests: number; // Number of reported checks, including skips and failures.
  failed: number; // Failed checks. Execution errors are counted separately.
  skipped: number;
  errors: number;
  rules: {
    name: string;
    scripts: (
      | { name: string; path: string; status: "pass" | "fail"; checks: CheckResult[] }
      | { name: string; path: string; status: "error"; error: string }
    )[];
  }[];
}

// JSON request sent to each api-source script.
export const request: ScriptRequest = {
  "rule": {
    "name": "api-source",
    "description": "TypeScript API source under src/ and lib/.",
    "purpose": "Keep request handling easy to locate.",
    "architecture_notes": "API modules translate requests into application calls.",
    "responsibilities": ["Parse incoming requests.", "Map application results to responses."]
  },
  "files": ["lib/api/view.tsx", "src/modules/api/user.ts"],
  "values": {
    "requiredPath": "src/modules/api/user.ts",
    "minSelectedFiles": 2,
    "allowedExtensions": [".ts", ".tsx"],
    "requireLowercase": true
  }
};

// JSON response from check_required_path.py for the request above.
export const success: ScriptResponse = {
  "checks": [{"test": "required-path", "action": "pass"}]
};

// JSON response if the request omits src/modules/api/user.ts from files.
export const failure: ScriptResponse = {
  "checks": [{
    "test": "required-path",
    "action": "fail",
    "message": "Expected src/modules/api/user.ts among the selected files."
  }]
};

// JSON response from check_api_names.ts when the request also includes
// the selected file src/modules/api/User.ts.
export const failureWithLocation: ScriptResponse = {
  "checks": [{
    "test": "lowercase-api-name:lib/api/view.tsx",
    "action": "pass"
  }, {
    "test": "lowercase-api-name:src/modules/api/User.ts",
    "action": "fail",
    "message": "Use a lowercase API filename.",
    "location": {"file": "src/modules/api/User.ts"}
  }, {
    "test": "lowercase-api-name:src/modules/api/user.ts",
    "action": "pass"
  }]
};

// Example JSON output for an api-source run in which user.ts is missing
// and the Bun runtime cannot start.
export const report: RunReport = {
  "status": "fail",
  "durationMs": 42,
  "tests": 1,
  "failed": 1,
  "skipped": 0,
  "errors": 1,
  "rules": [{
    "name": "api-source",
    "scripts": [
      {"name": "required-path", "path": "script/check_required_path.py", "status": "fail", "checks": failure.checks},
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "error", "error": "bun executable not found"}
    ]
  }]
};
```

