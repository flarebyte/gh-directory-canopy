The filter command uses the example configuration and candidate paths in the
file-selection section. It does not invoke any validators.

**One rule.** Each output line is a project-relative file path. A rule with no
matches returns empty text or a JSON array of length zero.

```console
$ gh directory-canopy filter api-source --format text
lib/api/view.tsx
src/modules/api/user.ts
```

**All rules.** Each heading identifies the rule for the paths beneath it.
A rule with no matches still gets a heading.

```console
$ gh directory-canopy filter --all --format text
[api-source]
lib/api/view.tsx
src/modules/api/user.ts

[build-files]
Makefile
tools/Makefile
```

**Counts for all rules.** Each output line contains the rule name and count
separated by a tab. Rules with no matches return zero.

```console
$ gh directory-canopy filter --all --count --format text
api-source	2
build-files	2
```
