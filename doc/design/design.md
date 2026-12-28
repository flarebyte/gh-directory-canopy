# Directory Canopy specification

Project goals, rule configuration, file selection, current CLI behavior, and open design questions.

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

## Open questions

### Directory reference

#### Open questions

| concept | id | question |
| --- | --- | --- |
| directory-reference | reference-commands | Which operations should the CLI expose for maintaining a directory reference? |
| directory-reference | reference-format | What information should the reference record and how should it be stored? |
| directory-reference | reference-output | How should the CLI present matched rules and their purpose or responsibilities to developers? |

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

The candidate paths are the inputs to both example rules. The matching_rules column shows which rules select each path. An empty cell means neither rule selects it. The table describes matching behavior for verification. The CLI output format is an open design question.

### Project-root configuration

#### .gh-directory-canopy.cue example

```cue
// Example project-root configuration.
rules: [{
	name:               "api-source"
	description:        "TypeScript API source under src/ and lib/."
	purpose:            "Keep request handling easy to locate."
	architecture_notes: "API modules translate requests into application calls."
	responsibilities: [
		"Parse incoming requests.",
		"Map application results to responses.",
	]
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
}

export interface CanopyRule {
  name: string;
  description: string;
  purpose: string;
  architecture_notes: string;
  responsibilities: string[];
  filters?: FileFilters;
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

