# 4sight spec change implement agent migrate up

Apply prepared application database migrations for the current submitted spec
change. This command takes no arguments or flags. It is intended for the
implementing agent after code and migration tests pass. It does not prepare
migrations or mark the change implemented. Require a pending submitted change and
matching workspace and submitted specs; stop before mutation if either fails.

Determine the project identity using the inherited spec design. If it requires a
user answer, require the agent to provide that answer on standard input as
exactly one line: `4sight` or `application`. The implementation prompt must tell
the agent to ask the user before supplying the answer. If input is absent,
invalid, or unavailable, stop without mutation and explain that the project
identity must be clarified. Do not save the answer as project configuration.

Run shared preflight and process live submitted application schemas and retired
application databases with a submitted retirement entry. In an ordinary project,
never apply migrations for 4sight's own internal databases; direct the user to
`4sight upgrade` if the running binary requires an internal upgrade.

When 4sight is developing itself, its `4sight_migration` and `spec` databases
are the application databases for this command. The agent invokes the new source
using `go run ./cmd/4sight` from the repository root. For this command only,
shared preflight permits valid recorded histories that are complete older prefixes
of the running binary's embedded chains. It must still reject missing, divergent,
unknown, newer, or otherwise invalid histories before mutation. This exception
does not run `4sight upgrade` or refresh its managed files.

Hold the project lock for the entire operation and revalidate both histories and
target chains under it. Before mutation, verify the submitted source migration
chains, their expected IDs, and their bytes match the running binary's embedded
chains. Apply `4sight_migration` first, then `spec`. Their existing internal
tracking tables are authoritative; never create replacement application tracking
tables for these names. Record each applied ID and SQL digest once. After migration, use `go run ./cmd/4sight`
for verification and `agent done`. If interrupted or a migration fails, report
the last completed steps and stop for safe reconciliation or repair; never replay
an uncertain migration. Do not claim the change complete on partial success.

Before any application migration, if an application database exists without a
complete trustworthy recorded migration history, stop and require restoration
or explicit reconciliation; never assume it is new after internal database
loss or replay its migration chain.

For each newly introduced application database, create its dedicated migration
tracking table in `4sight_migration` as application migration bookkeeping, using
the schema-defined standard tracking table and safe identifier handling. Create
it only if the application database has never been created and no conflicting
tracking state exists. An interrupted creation may be retried only when durable
evidence identifies it as the same operation and the existing table has the
expected definition and no conflicting history; otherwise fail and report repair
guidance. This bookkeeping
is not an internal version upgrade. Existing application tracking tables and
history must be preserved. Serialize with upgrade and other migration operations.

For each database, resolve its submitted target and validate its chain and
recorded history under the project lock using the shared convention. Apply
missing SQL entries in parent order through the target, recording each ID,
digest and timestamp atomically with the SQL where supported. If the target is
already applied, do nothing. Stop on missing targets, forks, or inconsistent
history. Do not use filesystem migration pointers.

If the backend cannot atomically apply and record a migration, make an
interruption recoverable where possible; otherwise stop and report that manual
repair may be needed. Never blindly replay a migration whose application is
uncertain. Report the database and last completed migration on failure.
Reconcile incomplete retirement before ordinary existence checks.

For a final retirement entry, first apply all pending preceding SQL migrations
in order. Execute no SQL for the retirement itself; perform the retirement
protocol in the migration design, recording its retirement only as part of its recoverable completion. A completed retirement is skipped on later
runs, including after garbage collection. Fail on a missing retirement entry for a deleted
submitted schema whose database was created, or a retirement entry that is not final. Never recreate
a retired database from its retained chain.
