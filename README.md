# gh-directory-canopy

Directory Canopy is a GitHub CLI extension for maintaining a reference of a project's directory structure. Describe why a rule exists and inspect which project files it matches. Script execution is planned.

![Canopy of tree knowledges](./gh-directory-canopy-hero.jpg)

Build and try the command from this checkout with Go 1.24.1 or newer.

```sh
go run ./cmd/gh-directory-canopy --help
```

Once a release is available, install it through the GitHub CLI.

```sh
gh extension install flarebyte/gh-directory-canopy
gh directory-canopy --help
```

Place a [Canopy configuration](doc/design-meta/examples/.gh-directory-canopy.cue) at the root of your project. Run the commands below from the root or one of its subdirectories.

```sh
gh directory-canopy describe api-source
gh directory-canopy filter api-source --format json
gh directory-canopy filter --all --count
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for local checks.
