### One script through a single-script rule

The example configuration's `build-files` rule runs only the
`required-path` script. These examples use `devOutput.style: "summary"`.

**Success**. The root `Makefile` is selected. Exit status 0.

```console
$ gh directory-canopy run build-files
LINT PASS duration=23ms tests=1 failed=0 skipped=0 errors=0
```

**Failure**. Only `tools/Makefile` is selected, so the required root file is
missing. Exit status 1.

```console
$ gh directory-canopy run build-files
LINT FAIL duration=23ms tests=1 failed=1 skipped=0 errors=0
FAILED:
- build-files / required-path (script/check_required_path.py) / required-path
  Expected Makefile among the selected files.
```

### All rules and scripts

These examples use `devOutput.style: "per_test"` and `showPassed: true`.
Each check identifies its rule, script, and check name. The durations are
illustrative. The examples show plain text. With color enabled, the terminal
renders `✓` in green and `✗` in red.

**Success**. Both API files and the root `Makefile` are selected. Exit status 0.

```console
$ gh directory-canopy run --all
✓ api-source / required-path / required-path
✓ api-source / api-filenames / lowercase-api-name:lib/api/view.tsx
✓ api-source / api-filenames / lowercase-api-name:src/modules/api/user.ts
✓ build-files / required-path / required-path
LINT PASS duration=64ms tests=4 failed=0 skipped=0 errors=0
```

**Failure**. An additional selected API file named `User.ts` fails the
lowercase check. The build rule still runs and passes. Exit status 1.

```console
$ gh directory-canopy run --all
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
```

Set `devOutput.format: "json"` to get the same outcomes grouped by rule and
script, with structured check locations. The script protocol section includes
an aggregate JSON example.
