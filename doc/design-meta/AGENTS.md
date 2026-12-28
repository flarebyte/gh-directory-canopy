# Working with Directory Canopy specifications

Use this folder as the source for project specifications. Read [the generated
report](../design/design.md) for an overview.

From the repository root, look up relevant concepts and the rows that use them.

```sh
rg -n -i 'help|directory reference' doc/design-meta/examples/concepts.csv
rg -l -F 'cli.usage' doc/design-meta/examples -g '*.csv'
rg -n '(^|,)"?cli\.usage"?(,|$)' doc/design-meta/examples -g '*.csv'
head -n 1 doc/design-meta/examples/specifications.csv
rg -n 'examples/|relationships:' doc/design-meta/app.flyb.cue
```

Text matches identify candidate rows. Use a CSV parser for exact column
filtering. Search the example files directly for CLI invocations and details
outside the tables.

Keep `examples/concepts.csv` as the canonical concept registry. Reuse stable
IDs and keep records on one physical line where possible. Record agreed scope
and verified behavior in `examples/specifications.csv`, using the status to
distinguish goals from implemented behavior. Keep unresolved design decisions
in `examples/open-questions.csv`.

Update `examples/cli.sh` when documenting commands. For a specified JSON
payload, add an exported TypeScript type and matching typed example values
under `examples/`. Register new source files in `app.flyb.cue`.

Validate CSV structure and concept references with the flyb-design-meta
skill's `scripts/validate_csv.py` against `doc/design-meta/examples`. Run
`gh flarebyte doc` with `flyb` on PATH to validate the manifest and regenerate
`doc/design/design.md`.
