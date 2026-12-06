# Quick Start

MaskRiver operates on authorised, isolated, disposable SQLite or MySQL 8.0.46
copies. It is not an anonymisation or production-stable tool.

1. Build or install the linux/amd64 release; verify `sha256sum -c SHA256SUMS`.
2. Create separate source and target SQLite files (never point both at the same file).
3. Scan and preview:
   ```sh
   maskriver scan  --source source.db --target target.db --scope people.email ...
   maskriver mask  --source source.db --target target.db --scope people.email     --strategy fake_email --key-id demo --key-file key.bin
   ```
4. Issue an approval in a separate process (see approval guide).
5. Apply only with the approval and explicit intent:
   ```sh
   maskriver mask --source ... --target ... --scope ... --key-file key.bin \
     --trust-file trust.json --history-dir history --approved --apply
   ```
6. Strict validation:
   ```sh
   maskriver validate --source ... --target ... --scope ... \
    --strategy fake_email --key-id demo --key-file key.bin --strict
   ```

`--strict` requires a full untruncated scan and an adapter integrity check; it
fails closed if the adapter cannot provide one. For MySQL use `--dialect mysql` with two DSNs; see the [MySQL tutorial](mysql.md).
Streaming/recovery remains SQLite-only. See [limitations](../m3/platform-matrix.md).

## v1.1.0 candidate: UNIQUE email and JSON validation

Build the candidate from source; v1.0.1 downloads do not contain these features.
For an isolated SQLite copy with one NOT NULL, non-primary-key, single-column
UNIQUE email using default BINARY comparison, add `--sqlite-unique-email` to
both the `mask` preview and the approved apply command. Use `fake_email` and
set `--batch-size` to cover the entire table (at most 1000 rows). Each initial
database must be at most 512 KiB, with at most four indexes on the planned table,
4096-byte projected row limit and default cache. Do not combine with streaming
or resume. The separate approve command and its signature requirements are
unchanged. A collision or unsupported constraint refuses the operation.

For machine-readable validation, append `--format json` to step 6. Stdout is
one object with `schema_version: maskriver.validate.v1`, status, complete, strict,
coverage and issues; diagnostics are on stderr. Accept only exit 0, the expected
schema version, status pass, complete=true and strict=true. Strict mode also
compares unplanned columns on the planned tables by aligned primary key.
