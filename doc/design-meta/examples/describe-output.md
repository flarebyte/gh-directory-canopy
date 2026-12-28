Use `describe` to see why a rule exists. The command reads metadata from the
project configuration. It does not scan files or execute validators.

```console
$ gh directory-canopy describe api-source --format text
api-source
Description: TypeScript API source under src/ and lib/.
Purpose: Keep request handling easy to locate.
Architecture notes: API modules translate requests into application calls.
Responsibilities:
- Parse incoming requests.
- Map application results to responses.
```

`describe --all` prints the same fields for each rule in configuration order.
Use `--format json` for the same metadata in structured form.
