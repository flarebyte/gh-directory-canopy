# gh-directory-canopy

Directory Canopy is a GitHub CLI extension for maintaining a reference of a project's directory structure. Describe why a rule exists, inspect which files it matches, and run Python or Bun validators against those files.

![Canopy of tree knowledges](./gh-directory-canopy-hero.jpg)

## Install

Install a published build through the GitHub CLI. The examples below describe the commands in this checkout. See [CONTRIBUTING.md](CONTRIBUTING.md) to try them directly from source.

```sh
gh extension install flarebyte/gh-directory-canopy
gh directory-canopy --help
```

## Use a rule

Place a [.gh-directory-canopy.cue configuration](doc/design-meta/examples/.gh-directory-canopy.cue) in your project. The CLI uses the nearest ancestor containing that file. Run the following from the configuration directory or one of its subdirectories in a Git worktree. Replace `api-source` with the configured rule name if you adapt the example.

```sh
gh directory-canopy describe api-source
gh directory-canopy filter api-source --format json
gh directory-canopy filter --all --count
```

The first command explains the rule, the second lists matching files, and the third counts matches across all rules. To inspect the script's settings or run checks, place the configured scripts at their project-relative paths and install the runtimes they use. The [example scripts](doc/design-meta/examples/script) use Python 3 and Bun.

`script-help`, `validate`, and `run` execute project code with your permissions and may install packages during dependency setup.

```sh
gh directory-canopy script-help api-source required-path
gh directory-canopy validate --all
gh directory-canopy run --all --format json
```

Use [TECHNICAL_DESIGN.md](TECHNICAL_DESIGN.md) for runtime requirements and exit codes.
