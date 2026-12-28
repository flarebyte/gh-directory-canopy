# Directory Canopy specification

Project goals, current CLI behavior, and open design questions.

## CLI and project scope

### Project scope and CLI behavior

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

## Concept registry

### Specification concepts

#### Concept registry

| description | id | parent |
| --- | --- | --- |
| GitHub CLI extension interface | cli |  |
| Help and argument handling | cli.usage | cli |
| Reference of a project's directory structure | directory-reference |  |

## Open questions

### Directory reference

#### Open questions

| concept | id | question |
| --- | --- | --- |
| directory-reference | reference-commands | Which operations should the CLI expose for maintaining a directory reference? |
| directory-reference | reference-format | What information should the reference record and how should it be stored? |

