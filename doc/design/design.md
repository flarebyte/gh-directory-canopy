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

# Replay a request captured for each script from the project checkout.
python3 script/check_required_path.py < required-path-request.json
bun --no-install run script/check_api_names.ts < api-filenames-request.json

# Run integration tests with the repository's configured Flarebyte runtime.
gh flarebyte e2e

# Inspect one script or validate settings without running checks.
gh directory-canopy script-help api-source required-path
gh directory-canopy validate api-source
gh directory-canopy validate --all

# Inspect a script with its runtime before updating an older CUE entry.
printf '%s\n' '{"command":"help"}' | python3 script/check_required_path.py

# Inspect matches without running scripts.
gh directory-canopy filter api-source
gh directory-canopy filter api-source --format json
gh directory-canopy filter --all
gh directory-canopy filter --all --format json
gh directory-canopy filter --all --count
gh directory-canopy filter --all --count --format json

# Read why rules exist without scanning files or running scripts.
gh directory-canopy describe api-source
gh directory-canopy describe api-source --format json
gh directory-canopy describe --all
gh directory-canopy describe --all --format json
```

#### Specifications

| concept | description | id | status |
| --- | --- | --- | --- |
| directory-reference | Maintain a reference of a project's directory structure. | project-purpose | goal |
| cli.usage | With no arguments or a single help flag (--help or -h) print usage to standard output and return exit status 0. | cli-help | implemented |
| cli.usage | The initial help-only executable rejects all other arguments with a usage error on standard error and exit status 2. | cli-invalid-arguments | implemented |
| directory-reference.configuration | Read .gh-directory-canopy.cue from the project root. It can coexist with .gh-flarebyte.cue without requiring that file. | root-configuration | specified |
| directory-reference.configuration | Each rule has name, description, purpose, architecture_notes, and responsibilities. Use name to identify the rule, description to summarize its scope, purpose to explain why the files exist, architecture_notes to describe their architectural role, and responsibilities to list what they own. | rule-metadata | specified |
| directory-reference.filtering | Each rule independently selects candidate files through its optional filters. Directory filters match file ancestors. | rule-selection | specified |
| directory-reference.filtering | Match case-sensitive project-relative paths with forward slashes. | relative-paths | specified |
| directory-reference.filtering | Require a match in every non-empty include property. Any value in a property can satisfy it. An absent or empty include admits every candidate. | include-logic | specified |
| directory-reference.filtering | Reject a candidate when any value in any non-empty exclude property matches. Exclusion takes precedence over inclusion. | exclude-logic | specified |
| directory-reference.filtering | Use path.Ext and compare the final extension exactly, including its leading dot. An empty string matches paths without an extension as determined by path.Ext. | file-extensions | specified |
| directory-reference.filtering | Match each name pattern against path.Base using path.Match regardless of directory depth. | file-names | specified |
| directory-reference.filtering | Use strings.HasPrefix against the whole relative path. Require a literal project-relative directory path with forward slashes, exactly one trailing slash, and no empty, dot, or parent segments. Match descendants at any depth. | literal-prefixes | specified |
| directory-reference.filtering | Split the parent path into slash-separated components and use path.Match independently on each component. Root-level files have no parent components to match. | directory-components | specified |
| directory-reference.filtering | Use Go standard-library path.Match for globs, including *, ?, and character classes. Double stars have no recursive meaning. Brace expansion and pattern negation are unsupported. | glob-syntax | specified |
| directory-reference.filtering | Validate every path.Match pattern and directory prefix in configuration before selecting files, including when the candidate list is empty. | invalid-filter | specified |
| directory-reference.execution | Run exactly one named rule with run <rule-name> or every rule with run --all. Rule names are unique and case-sensitive. Require exactly one selector. | run-selection | specified |
| directory-reference.execution | Discover candidate files once per invocation. Run selected rules and their scripts in configuration order. Compute matches once per rule and reuse the same metadata, files, and values for each script with its own configured version. Run scripts even when the file list is empty. Continue after script failures and report every outcome. | run-order | specified |
| directory-reference.execution | Each rule has one or more scripts. Require a non-empty script name unique within its rule, a project-relative path, and a version. Runtime and dependencies are optional. Rule values are an optional map with string keys shared by the rule's scripts. | script-configuration | specified |
| directory-reference.execution | Resolve entry points and dependency roots within the project after following symlinks. Require regular script files with .py for python3 or .ts, .mts, .cts, or .tsx for bun. Execute directly with the project root as the working directory. | script-paths | specified |
| directory-reference.execution | Default to python3. For uv dependencies require pyproject.toml and uv.lock, run uv sync --locked at the dependency root, and execute with uv run --project <root> --no-sync python3 <script> from the project root. | python-runtime | specified |
| directory-reference.execution | For bun dependencies require package.json and bun.lock, run bun install --frozen-lockfile --ignore-scripts at the dependency root, and invoke bun --no-install run <script> from the project root. | bun-runtime | specified |
| directory-reference.protocol | Write one UTF-8 JSON object to standard input and close it. Include command in every request. For run include the configured version, rule metadata, sorted unique project-relative files, and values. For validate include only command, version, and values. For help include only command. | script-request | specified |
| directory-reference.protocol | Read exactly one UTF-8 JSON object from standard output. Echo command and include the script's declared version. A completed run reports each check using test and action (pass, fail, or skip). A failed check requires a message and may include a project-relative file and one-based line and column. | script-result | specified |
| directory-reference.protocol | A script exits zero after emitting a valid response, including invalid values and failed checks. Nonzero exit, missing or malformed JSON, or an invalid response is an execution error. Standard error is reserved for logs and runtime diagnostics. | script-exit | specified |
| directory-reference.reporting | Exit 2 for invalid invocation, invalid configuration, or a script response with validation issues. Otherwise exit 1 for failed checks or execution errors and 0 for success. Keep configuration issues and execution errors separate from failed check counts. | report-status | specified |
| directory-reference.reporting | Write formatted run and validate reports to standard output, including check failures and execution errors. Use Flarebyte-style LINT PASS or LINT FAIL summaries with duration and totals. per_test adds pass, fail, and skip rows. showPassed hides passing detail and summaries. Identify failures by rule and configured script name, with the script path and diagnostic details. Send script logs and top-level command errors to standard error. | report-text | specified |
| directory-reference.reporting | With devOutput.format set to json, emit one aggregate run or validation result on standard output once execution begins. Include rule names, script names and paths, checks, validation issues, and execution errors. Omit terminal formatting. Send runtime logs and top-level command errors to standard error. | report-json | specified |
| directory-reference.protocol | Allow strings, arrays of strings (including empty arrays), finite JSON numbers, and booleans. Preserve types from CUE to JSON without coercion. Reject null, nested objects, and arrays containing non-string values. | rule-value-types | specified |
| directory-reference.protocol | Canopy validates the shared value types before execution. Each script validates the keys it consumes and ignores the remaining keys so multiple scripts can share the rule's values. | rule-value-validation | specified |
| directory-reference.protocol | Use a positive safe integer for the values contract version in the CUE script entry and the script. Require exact equality for validate and run. Reject mismatches before checking fields or running checks. Increment the script version when existing configuration needs to change. | script-version | specified |
| directory-reference.protocol | For a mismatch return version_mismatch at /version and include migration instructions when the script knows how to upgrade from the configured version. State which values to change and which version to pin. Never rewrite configuration automatically. | script-migration | specified |
| directory-reference.protocol | Help returns the script's current version, purpose, and definitions of each accepted value key, including type, requiredness, and description. Include applicable constraints, defaults, and examples. Help does not depend on the configured version or values and does not read candidate files. | script-help | specified |
| directory-reference.protocol | Validate checks the version and values without running checks, selecting files, or reading their contents. Return status valid if accepted or invalid with one or more issues. The run command must use the same validation logic before any checks and return the same issues when blocked. | validate-values | specified |
| directory-reference.protocol | Each issue includes a JSON Pointer into the request, a stable code (required, invalid_type, invalid_value, or version_mismatch), and a message explaining what to set or change. Include actual and expected versions in mismatch messages. | validation-issues | specified |
| directory-reference.execution | Use script-help <rule-name> <script-name> to show a script's help and validate <rule-name> or validate --all to validate configured scripts without selecting files. Validate continues across scripts and reports all outcomes. Text help lists types and requiredness, and JSON help returns the structured script response. | script-inspection-cli | specified |
| directory-reference.protocol | Canopy rejects a response whose command does not match the request. A successful validate or completed run must also echo the pinned version. Help and invalid responses can report a different version so developers can inspect and migrate. | response-version | specified |
| directory-reference.reporting | Report blocked scripts as invalid with their version and issues. Text mode shows the rule and script names, issue field, code, message, and any migration advice. JSON mode retains those structured fields. Represent successful validate as a passing script with an empty check list. | validation-report | specified |
| directory-reference.protocol | A run or validate response may include a reports array of distinct project-relative file paths. Scripts write and close each file before responding. Use forward slashes. Require each path to resolve to an existing regular file inside the project root after resolving symlinks. Treat invalid references as execution errors. | script-report-files | specified |
| directory-reference.reporting | Preserve report paths on their script entry in aggregate JSON and print them with the rule and script name in text mode, including when showPassed hides passing summaries. Omitting reports or returning an empty list contributes no report paths. | report-file-discovery | specified |
| directory-reference.execution | Set scriptTimeoutSeconds at the configuration root to change the 30-second default. A script entry can override it with timeoutSeconds. Both fields accept positive whole seconds. Reject zero, negative, or fractional values as configuration errors. | script-timeout-settings | specified |
| directory-reference.execution | Apply a fresh deadline to each script invocation for run, validate, or help, starting when the runtime is launched. The deadline covers sending the request, reading the response, and waiting for script exit. Dependency preparation is outside this deadline. | script-timeout-execution | specified |
| directory-reference.reporting | Terminate and reap the script process when its deadline expires. Report an execution error with the rule, script, command, and effective timeout. Discard any response from the timed-out invocation and continue with the remaining selected scripts. | script-timeout-report | specified |
| directory-reference.reporting | With text color enabled, render passing check ticks and PASS in green and failing check crosses and FAIL in red. Keep the skipped-check symbol uncolored. Preserve the symbols and status words when color is disabled. NO_COLOR takes precedence and JSON mode has no ANSI color codes. | report-color | specified |
| directory-reference.filtering | Use filter <rule-name> or filter --all to select files without launching scripts, preparing their dependencies, or requesting script help or validation. Use the same file discovery and matching logic as run. Require exactly one selector. | filter-selection | specified |
| directory-reference.filtering | For one rule, text emits one relative file path per line and JSON emits an array of path strings. For all rules, text groups paths under rule headings and JSON emits an array of objects with rule and files fields. Preserve configuration order across rules and sort and deduplicate files within each rule. Include rules with no matches. A path may appear under multiple rules. | filter-output | specified |
| directory-reference.filtering | Use filter --all --count to emit each rule's matching file count, including zero. Reject --count with a single rule selector. Text emits one tab-separated rule name and count per line. JSON emits an array of objects with rule and count fields. Count each path once per rule and omit file paths from the output. | filter-count | specified |
| directory-reference.reporting | Use --format text or --format json to override devOutput.format for a filter invocation. Send results to standard output and errors to standard error. Exit 0 for successful filtering even when the result is empty, 1 for file discovery errors, and 2 for invalid arguments or configuration. | filter-format | specified |
| directory-reference.configuration | Starting from the current working directory, walk upward and use the nearest ancestor with .gh-directory-canopy.cue as the project root. If no configuration is found, report a configuration error. Resolve configured paths from that root. | project-root-discovery | specified |
| directory-reference.filtering | For run and filter, enumerate tracked files and untracked files that Git does not ignore from the project root. Use NUL-delimited git ls-files output and scope enumeration to the project subtree. Include tracked files even if an ignore rule matches them. Require the project root to be in a Git worktree. | candidate-discovery | specified |
| directory-reference.filtering | Evaluate rules against existing regular files. Skip deleted paths, directories, and symlinks, including paths reached through symlinked parent directories. Deduplicate candidates and normalize separators to forward slashes before applying filters. | candidate-file-types | specified |
| directory-reference | Keep the directory reference and its rule metadata in .gh-directory-canopy.cue. Compute file matches on demand. Canopy stores no separate file inventory. Scripts can write optional report files. | reference-persistence | specified |
| directory-reference.configuration | Use describe <rule-name> or describe --all to read configured rule metadata without discovering files, preparing dependencies, or running scripts. Require exactly one selector and preserve configuration order for all rules. | describe-selection | specified |
| directory-reference.reporting | Show rule name, description, purpose, architecture_notes, and responsibilities. Text uses labeled sections with one bullet per responsibility. JSON returns a metadata object for one rule and an array of those objects for all rules. Support --format text or --format json to override devOutput.format. | describe-output | specified |
| directory-reference.reporting | Write described metadata to standard output. Write argument or configuration errors to standard error and exit 2. Successful description exits 0. | describe-errors | specified |
| directory-reference.execution | Validate the configuration structure and selector before execution. Resolve script files and prepare runtimes and dependency roots only for selected scripts on run, validate, or script-help. Report failures to resolve or prepare a selected script as execution errors, with rule and script identity. | command-preflight | specified |
| directory-reference.execution | Reject unknown rule or script names, repeated selectors, and conflicting selectors with exit status 2. Require non-empty rule and script names and disallow ASCII control characters and names beginning with a hyphen. | selector-errors | specified |
| directory-reference.reporting | Count each pass, fail, and skip check in tests. Count failed checks in failed and skipped checks in skipped. Count script execution errors in errors and scripts blocked by validation in invalid. Aggregate status is fail if any of failed, errors, or invalid is nonzero. Include invalid in text summaries when it is nonzero. | output-totals | specified |
| directory-reference.filtering | If a matched path contains a carriage return or newline, fail text list output before printing any paths and direct the user to JSON. JSON output and count mode still support those paths. Reject non-UTF-8 candidate paths during discovery because the script protocol requires UTF-8. | filter-text-paths | specified |
| directory-reference.configuration | Reject unknown configuration fields outside the values map. Report the offending field in the diagnostic. Require the rule metadata and script fields shown as required in the configuration types. | configuration-fields | specified |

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

### Inspect file matches

#### Filter JSON output

```ts
export type RuleFiles = string[];
export type AllRuleFiles = { rule: string; files: string[] }[];
export type AllRuleCounts = { rule: string; count: number }[];

// gh directory-canopy filter api-source --format json
export const apiFiles: RuleFiles = ["lib/api/view.tsx", "src/modules/api/user.ts"];

// gh directory-canopy filter --all --format json
export const ruleFiles: AllRuleFiles = [
  { "rule": "api-source", "files": apiFiles },
  { "rule": "build-files", "files": ["Makefile", "tools/Makefile"] },
];

// gh directory-canopy filter --all --count --format json
export const ruleCounts: AllRuleCounts = [
  { "rule": "api-source", "count": 2 },
  { "rule": "build-files", "count": 2 },
];
```

#### Filter text output

```yaml
notes: |
  The examples use the configured rules and candidate paths in the file-selection section.
  Filter runs no validators.
examples:
  - name: one-rule
    description: "Each line is a relative file path. No matches yield empty text or an empty JSON array."
    command: gh directory-canopy filter api-source --format text
    stdout: |
      lib/api/view.tsx
      src/modules/api/user.ts
    exitCode: 0
  - name: all-rules
    description: "Each heading identifies a rule. Rules with no matches still have a heading."
    command: gh directory-canopy filter --all --format text
    stdout: |
      [api-source]
      lib/api/view.tsx
      src/modules/api/user.ts

      [build-files]
      Makefile
      tools/Makefile
    exitCode: 0
  - name: all-rule-counts
    description: "A tab separates each rule name and count. Rules with no matches return zero."
    command: gh directory-canopy filter --all --count --format text
    stdout: |
      api-source	2
      build-files	2
    exitCode: 0
```

### Inspect rule metadata

#### Describe JSON output

```ts
import type { RuleMetadata } from "./configuration";

export type DescribeRule = RuleMetadata;
export type DescribeAllRules = RuleMetadata[];

// gh directory-canopy describe api-source --format json
export const apiSource: DescribeRule = {
  "name": "api-source",
  "description": "TypeScript API source under src/ and lib/.",
  "purpose": "Keep request handling easy to locate.",
  "architecture_notes": "API modules translate requests into application calls.",
  "responsibilities": [
    "Parse incoming requests.",
    "Map application results to responses."
  ]
};

// gh directory-canopy describe --all --format json
export const rules: DescribeAllRules = [
  apiSource,
  {
    "name": "build-files",
    "description": "Makefiles at any directory depth.",
    "purpose": "Document the build entry point.",
    "architecture_notes": "Makefiles define developer commands for their directories.",
    "responsibilities": ["Provide the build targets."]
  }
];
```

#### Describe text output

```yaml
command: gh directory-canopy describe api-source --format text
stdout: |
  api-source
  Description: TypeScript API source under src/ and lib/.
  Purpose: Keep request handling easy to locate.
  Architecture notes: API modules translate requests into application calls.
  Responsibilities:
  - Parse incoming requests.
  - Map application results to responses.
exitCode: 0
```

### Project-root configuration

#### .gh-directory-canopy.cue example

```cue
// Example project-root configuration.
scriptTimeoutSeconds: 30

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
		name:    "required-path"
		path:    "script/check_required_path.py"
		version: 2
	}, {
		name:           "api-filenames"
		path:           "script/check_api_names.ts"
		runtime:        "bun"
		timeoutSeconds: 60
		version:        1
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
		name:    "required-path"
		path:    "script/check_required_path.py"
		version: 2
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
  scriptTimeoutSeconds?: number; // Positive integer. Default: 30.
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

export type RuleScript = {
  name: string;
  path: string;
  version: number; // Positive integer pinned to the script's values contract.
  timeoutSeconds?: number; // Overrides scriptTimeoutSeconds for this entry.
} & (
  | { runtime?: "python3"; dependencies?: { manager: "uv"; root: string } }
  | { runtime: "bun"; dependencies?: { manager: "bun"; root: string } }
);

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

### Example command output

#### Success and failure examples

```yaml
notes: |
  Single-rule examples use summary style. All-rule examples use per_test style with showPassed enabled.
  Durations are illustrative. Terminal color renders ticks green and crosses red when enabled.
  JSON mode groups the same outcomes by rule and script and preserves structured check locations.
examples:
  - name: single-rule-success
    description: "The required-path script selects the root Makefile."
    command: gh directory-canopy run build-files
    stdout: |
      LINT PASS duration=23ms tests=1 failed=0 skipped=0 errors=0
    exitCode: 0
  - name: single-rule-failure
    description: "Only tools/Makefile is selected, so the required root file is missing."
    command: gh directory-canopy run build-files
    stdout: |
      LINT FAIL duration=23ms tests=1 failed=1 skipped=0 errors=0
      FAILED:
      - build-files / required-path (script/check_required_path.py) / required-path
        Expected Makefile among the selected files.
    exitCode: 1
  - name: all-rules-success
    description: "Both API files and the root Makefile are selected."
    command: gh directory-canopy run --all
    stdout: |
      ✓ api-source / required-path / required-path
      ✓ api-source / api-filenames / lowercase-api-name:lib/api/view.tsx
      ✓ api-source / api-filenames / lowercase-api-name:src/modules/api/user.ts
      ✓ build-files / required-path / required-path
      LINT PASS duration=64ms tests=4 failed=0 skipped=0 errors=0
    exitCode: 0
  - name: all-rules-failure
    description: "An additional User.ts fails the lowercase check. The build rule still passes."
    command: gh directory-canopy run --all
    stdout: |
      ✓ api-source / required-path / required-path
      ✓ api-source / api-filenames / lowercase-api-name:lib/api/view.tsx
      ✗ api-source / api-filenames / lowercase-api-name:src/modules/api/User.ts
      ✓ api-source / api-filenames / lowercase-api-name:src/modules/api/user.ts
      ✓ build-files / required-path / required-path
      LINT FAIL duration=64ms tests=5 failed=1 skipped=0 errors=0
      FAILED:
      - api-source / api-filenames (script/check_api_names.ts) / lowercase-api-name:src/modules/api/User.ts
        at src/modules/api/User.ts
        Use a lowercase API filename.
    exitCode: 1
```

### Example validators

#### Bun API filename validator

```ts
import { basename } from "node:path";
import type {
  CheckResult, ScriptRequest, ScriptResponse, ValidationIssue,
} from "../script-protocol";

const version = 1;

function validate(expectedVersion: number, value: unknown): ValidationIssue[] {
  if (expectedVersion !== version) {
    return [{
      field: "/version",
      code: "version_mismatch",
      message: `Configured version ${expectedVersion} does not match script version ${version}.`,
    }];
  }
  if (value !== undefined && typeof value !== "boolean") {
    return [{
      field: "/values/requireLowercase",
      code: "invalid_type",
      message: "Expected a boolean for requireLowercase.",
    }];
  }
  return [];
}

function respond(request: ScriptRequest): ScriptResponse {
  const { command } = request;
  if (command === "help") {
    return {
      command,
      version,
      description: "Check that selected files have lowercase basenames.",
      fields: [{
        name: "requireLowercase",
        type: "boolean",
        required: false,
        description: "Set false to skip the lowercase check.",
        default: true,
        examples: [true, false],
      }],
    };
  }
  if (command !== "run" && command !== "validate") {
    throw new Error(`Unsupported command: ${command}`);
  }

  const value = request.values.requireLowercase;
  const [issue, ...rest] = validate(request.version, value);
  if (issue) return { command, version, status: "invalid", issues: [issue, ...rest] };
  if (command === "validate") return { command, version, status: "valid" };

  const checks: CheckResult[] = value === false
    ? [{ test: "lowercase-api-name", action: "skip", message: "Lowercase check disabled." }]
    : request.files.map((file): CheckResult => {
      const test = `lowercase-api-name:${file}`;
      const name = basename(file);
      if (name === name.toLowerCase()) return { test, action: "pass" };
      return {
        test, action: "fail", message: "Use a lowercase API filename.", location: { file },
      };
    });
  return { command, version, status: "completed", checks };
}

console.log(JSON.stringify(respond(await Bun.stdin.json())));
```

#### Python required-path validator

```python
"""Check that the rule's configured path appears in its selected files."""

import json
import sys

VERSION = 2


def validate(version, values):
    if version != VERSION:
        issue = {
            "field": "/version",
            "code": "version_mismatch",
            "message": f"Configured version {version} does not match script version {VERSION}.",
        }
        if version == 1:
            issue["migration"] = {
                "fromVersion": 1,
                "toVersion": VERSION,
                "instructions": "Rename values.path to values.requiredPath and set the script entry version to 2.",
            }
        return [issue]

    issue = {"field": "/values/requiredPath"}
    if "requiredPath" not in values:
        return [dict(issue, code="required", message="Set requiredPath.")]
    path = values["requiredPath"]
    if not isinstance(path, str):
        return [dict(issue, code="invalid_type", message="Expected a string for requiredPath.")]
    if "\\" in path or any(part in ("", ".", "..") for part in path.split("/")):
        return [dict(issue, code="invalid_value", message="Expected a normalized slash-separated project path.")]
    return []


def respond(request):
    command = request["command"]
    response = {"command": command, "version": VERSION}
    if command == "help":
        return dict(response, description="Check that a configured path appears in the selected files.", fields=[{
            "name": "requiredPath",
            "type": "string",
            "required": True,
            "description": "Project-relative path that must be selected.",
            "constraints": ["Use forward slashes and omit empty, dot, and parent segments."],
            "examples": ["src/modules/api/user.ts"],
        }])
    if command not in ("run", "validate"):
        raise ValueError(f"Unsupported command: {command}")

    issues = validate(request["version"], request["values"])
    if issues:
        return dict(response, status="invalid", issues=issues)
    if command == "validate":
        return dict(response, status="valid")

    required = request["values"]["requiredPath"]
    result = {"test": "required-path", "action": "pass"}
    if required not in request["files"]:
        result["action"] = "fail"
        result["message"] = f"Expected {required} among the selected files."
    return dict(response, status="completed", checks=[result])


print(json.dumps(respond(json.load(sys.stdin))))
```

### Flarebyte tooling conventions

#### Runtime and output conventions

```yaml
sections:
  - title: Rule values
    notes: |
      values passes named settings to every script in a rule. The example uses requiredPath: "src/modules/api/user.ts" for a specific file, minSelectedFiles: 2 for a minimum file-count threshold, allowedExtensions: [".ts", ".tsx"] for a list of extensions, and requireLowercase: true for a toggle.

      A validator defines which keys it uses and what they mean. For example, a file-count validator would require minSelectedFiles to be a non-negative integer. Canopy passes the number 2 as a JSON number and preserves the order of string arrays. An omitted values block yields {}.
  - title: Runtime and test alignment
    notes: |
      Use the same tooling conventions as gh flarebyte script and gh flarebyte e2e. Canopy invokes the runtime directly to deliver the JSON request on stdin and capture the response. A script without a dependency block uses the installed runtime. For dependencies, use the same locked project and dependency root as the Flarebyte suite when the script tests share its packages. Keep Bun entry points in the Bun project when using an isolated dependency root so imports resolve from its installed dependencies.

      Continue to run integration tests with gh flarebyte e2e. Its Python mode discovers test_*.py with unittest and its Bun mode runs bun test with a JUnit reporter. A suite can invoke the Canopy CLI or replay JSON fixtures against rule scripts. Select the test suite's runtime in .gh-flarebyte.cue independently of the per-script runtime in .gh-directory-canopy.cue. A Python suite can exercise a rule that launches both runtimes.

      For example, when the Python validator and its integration tests share a locked uv project at the repository root, set dependencies: {manager: "uv", root: "."} on the Canopy script entry. Use the same dependency block in the Flarebyte suite.

      For a Bun suite, use runtime: "bun" and dependencies: {manager: "bun", root: "."} when the repository root has the Bun project and lockfile.
    flarebyteConfiguration: |
      e2e: {
        runtime: "python3"
        root: "e2e"
        dependencies: {manager: "uv", root: "."}
      }
  - title: Reporting alignment
    notes: |
      Flarebyte normalizes the test frameworks' native reports into per-test outcomes and a terminal summary. Canopy uses the same test and action keys as Flarebyte's Python E2E events, with optional diagnostic details. Scripts supply check results and Canopy computes the totals and formats the output. Canopy attributes failures using the configured script name, including when a script fails to start or return JSON. An empty check list contributes zero tests and passes if the script completed successfully.

      Text mode uses the Flarebyte devOutput settings and symbols. When color is enabled, passing checks show a green ✓ and failing checks show a red ✗. The summary colors PASS green and FAIL red. Skipped checks use an uncolored ↷. color: "auto" follows the terminal and NO_COLOR disables color. The symbols and status words are also present in uncolored text. Example summary when a check fails:

      Set devOutput.format: "json" for machine-readable output. This is a Canopy setting. It includes all check results regardless of style, color, or showPassed.
    expectedOutputExcerpt: |
      LINT FAIL duration=42ms tests=2 failed=1 skipped=0 errors=0
      FAILED:
      - api-source / required-path (script/check_required_path.py) / required-path
        Expected src/modules/api/user.ts among the selected files.
  - title: Script commands and version pins
    notes: |
      Canopy uses the JSON command field to distinguish help, values validation, and a full run. Help can describe the current contract even if the CUE entry pins an older version. Validate and run both require an exact version match and use the same values validator. Validate needs no candidate files. A run with invalid values stops before any checks and returns the same structured issues as validate.

      For example, version 2 of the Python sample takes requiredPath. When the configuration still pins version 1, the script reports the mismatch and advises renaming values.path to values.requiredPath before changing the version pin. Then run gh directory-canopy validate api-source to check the updated values. Version numbers describe the script's configuration contract independently of the Directory Canopy release version.
  - title: Detailed report files
    notes: |
      A script can include reports: ["reports/canopy/api-source/required-path.json"] in its run or validate response after writing the file. Canopy lists these paths under the script that produced them. For example:

      The paths are relative to the project root. Scripts choose the report's format and contents. Check results and validation issues still appear in the command output, so opening a report is optional.
    expectedOutputExcerpt: |
      Report: api-source / required-path — reports/canopy/api-source/required-path.json
  - title: Script timeouts
    notes: |
      scriptTimeoutSeconds defaults to 30 for the project. An entry can set timeoutSeconds to override it. In the example configuration, the Python script inherits 30 seconds and the Bun script gets 60 seconds. Each help, validate, or run invocation gets its own deadline. A timeout is reported as a script execution error, and remaining scripts still run.
```

### Script protocol and result examples

#### Script request, responses, and aggregate JSON report

```ts
import type { RuleMetadata, RuleValue, RuleValues } from "./configuration";

export interface RunRequest {
  command: "run";
  version: number;
  rule: RuleMetadata;
  files: string[];
  values: RuleValues;
}

export type ScriptRequest =
  | RunRequest
  | { command: "validate"; version: number; values: RuleValues }
  | { command: "help" };

export interface ValueHelp {
  name: string;
  type: "string" | "string[]" | "number" | "boolean";
  required: boolean;
  description: string;
  constraints?: string[];
  allowedValues?: RuleValue[];
  default?: RuleValue;
  examples?: RuleValue[];
}

export interface HelpResponse {
  command: "help";
  version: number;
  description: string;
  fields: ValueHelp[];
}

export interface MigrationAdvice {
  fromVersion: number;
  toVersion: number;
  instructions: string;
}

export interface ValidationIssue {
  field: string; // JSON Pointer into the request, such as "/values/requiredPath".
  code: "required" | "invalid_type" | "invalid_value" | "version_mismatch";
  message: string;
  migration?: MigrationAdvice;
}

export interface ReportFiles {
  reports?: string[]; // Existing report files, relative to the project root.
}

export interface InvalidResponse extends ReportFiles {
  command: "run" | "validate";
  version: number;
  status: "invalid";
  issues: [ValidationIssue, ...ValidationIssue[]];
}

export type ScriptResponse =
  | HelpResponse
  | InvalidResponse
  | (ReportFiles & { command: "validate"; version: number; status: "valid" })
  | (ReportFiles & { command: "run"; version: number; status: "completed"; checks: CheckResult[] });

// Coordinates are positive integers. A column requires a line.
export type CheckLocation = { file: string } & (
  | { line?: never; column?: never }
  | { line: number; column?: number }
);

export type CheckResult =
  | { test: string; action: "pass" | "skip"; message?: string; location?: CheckLocation }
  | { test: string; action: "fail"; message: string; location?: CheckLocation };

export interface RunReport {
  status: "pass" | "fail";
  durationMs: number;
  tests: number; // Number of reported checks, including skips and failures.
  failed: number; // Failed checks. Execution errors are counted separately.
  skipped: number;
  errors: number;
  invalid: number; // Scripts blocked by invalid values or a version mismatch.
  rules: {
    name: string;
    scripts: (
      | (ReportFiles & { name: string; path: string; status: "pass" | "fail"; checks: CheckResult[] })
      | (ReportFiles & { name: string; path: string; status: "invalid"; version: number; issues: InvalidResponse["issues"] })
      | { name: string; path: string; status: "error"; error: string }
    )[];
  }[];
}

// JSON request sent to the api-source required-path script.
export const request: RunRequest = {
  "command": "run",
  "version": 2,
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
export const success: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": [{"test": "required-path", "action": "pass"}]
};

// JSON response if the request omits src/modules/api/user.ts from files.
export const failure: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": [{
    "test": "required-path",
    "action": "fail",
    "message": "Expected src/modules/api/user.ts among the selected files."
  }]
};

// Example from a validator that also writes a report before responding.
export const failureWithReports: ScriptResponse = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": failure.checks,
  "reports": ["reports/canopy/api-source/required-path.json"]
};

// JSON response from check_api_names.ts when the request also includes
// the selected file src/modules/api/User.ts.
export const failureWithLocation: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 1,
  "status": "completed",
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
  "invalid": 0,
  "rules": [{
    "name": "api-source",
    "scripts": [
      {
        "name": "required-path",
        "path": "script/check_required_path.py",
        "status": "fail",
        "checks": failure.checks,
        "reports": ["reports/canopy/api-source/required-path.json"]
      },
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "error", "error": "bun executable not found"}
    ]
  }]
};

export const helpRequest: ScriptRequest = {"command": "help"};

export const help: HelpResponse = {
  "command": "help",
  "version": 2,
  "description": "Check that a configured path appears in the selected files.",
  "fields": [{
    "name": "requiredPath",
    "type": "string",
    "required": true,
    "description": "Project-relative path that must be selected.",
    "constraints": ["Use forward slashes and omit empty, dot, and parent segments."],
    "examples": ["src/modules/api/user.ts"]
  }]
};

export const validateRequest: ScriptRequest = {
  "command": "validate",
  "version": 2,
  "values": {"requiredPath": 42}
};

export const invalidValues: InvalidResponse = {
  "command": "validate",
  "version": 2,
  "status": "invalid",
  "issues": [{
    "field": "/values/requiredPath",
    "code": "invalid_type",
    "message": "Expected a string for requiredPath."
  }]
};

export const validValues: ScriptResponse = {
  "command": "validate", "version": 2, "status": "valid"
};

// JSON output from validate api-source with an invalid requiredPath.
export const validationReport: RunReport = {
  "status": "fail",
  "durationMs": 25,
  "tests": 0,
  "failed": 0,
  "skipped": 0,
  "errors": 0,
  "invalid": 1,
  "rules": [{
    "name": "api-source",
    "scripts": [
      {
        "name": "required-path",
        "path": "script/check_required_path.py",
        "status": "invalid",
        "version": invalidValues.version,
        "issues": invalidValues.issues
      },
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "pass", "checks": []}
    ]
  }]
};

// Response when the CUE entry still pins version 1.
export const versionMismatch: InvalidResponse = {
  "command": "validate",
  "version": 2,
  "status": "invalid",
  "issues": [{
    "field": "/version",
    "code": "version_mismatch",
    "message": "Configured version 1 does not match script version 2.",
    "migration": {
      "fromVersion": 1,
      "toVersion": 2,
      "instructions": "Rename values.path to values.requiredPath and set the script entry version to 2."
    }
  }]
};

export const optionalFieldHelp: HelpResponse = {
  "command": "help",
  "version": 1,
  "description": "Check that selected files have lowercase basenames.",
  "fields": [{
    "name": "requireLowercase",
    "type": "boolean",
    "required": false,
    "description": "Set false to skip the lowercase check.",
    "default": true,
    "examples": [true, false]
  }]
};
```

