# Database migrations

Maintain one parent-linked migration chain for each database. The first entry
creates the database. Each later SQL entry changes the schema or data from its
parent. A final `.delete` entry may retire the database; it is not SQL and has
no successor.

Keep a durable history for each database, recording the ID and SHA-256 digest
of each applied SQL migration. Histories for several databases may reside in a
separate migrations database managed by the component that applies them.
Before preparing or applying migrations, verify that the recorded history is a
complete prefix of the chain and that every digest matches the corresponding
SQL file. Stop if an entry is missing, unexpected, changed, or conflicting.
Preserve applied migrations. Reconcile incomplete or conflicting unapplied
entries before continuing.

For existing histories without digests, adopt the migration files on disk as
truthful and record their digests only for entries established as applied by
the existing history. Stop if that history cannot be reconciled with the chain.

For each managed application database, 4sight stores the target migration ID
with the submitted change and derives the current migration from applied history.
Migration files are the chain and SQL source; do not use filesystem migration
pointers. A schema change requiring no SQL retains the existing target. The
migration ID required by application code identifies the chain version built
into that code. A runtime application may manage a separate migrations database
with distinct histories for all its databases; it does not depend on 4sight's
bookkeeping.

When a new ID collides, generate another random suffix. If multiple entries
have the same parent, stop and reconcile the fork. Stop with a clear error when
the four-digit sequence is exhausted; never wrap or reuse an ID.

If an interrupted migration's outcome is uncertain, stop for repair rather
than replaying it blindly. Serialize migrations and database access, and
revalidate the history and target before applying changes.

## Migration authoring

Before changing code for a submitted schema change, prepare the migrations
needed to move each affected database from its verified implemented state to
the final submitted schema. Infer indexes and constraints required by the
schema. Do not prepare migrations for unchanged schemas or intermediate spec
revisions. Account for data transformations as well as DDL, and verify that the
resulting database and application satisfy the submitted requirements. If no
SQL is needed, explain the evidence and retain the verified applied entry as
the submitted target. If the baseline, result, or database state cannot be
verified, stop and request reconciliation.

Schema specs imply an `id` primary key for entity tables unless they specify a
different key. Generate this implied key even though it is omitted from the
schema spec. Do not add a surrogate `id` to a pure join table; use its
referenced columns as a composite primary key unless specified otherwise.
Preserve specified natural keys, custom identifier formats, and nonstandard
primary-key constraints.

Resolve each reference against the referenced table's primary key. For a
single-column key, name the SQL foreign-key column by appending `_id` to the
conceptual reference name. For a composite key, create one compatible SQL
column per key component, named `<reference_name>_<component_name>_id`, and a
composite foreign-key constraint over those columns in target-key order. Do
not use one `<reference_name>_id` column for a composite key. If the schema
does not make the component mapping clear, stop and report the ambiguity.
Keep `_id` as an SQL implementation convention; schema specs describe
references semantically.

For an existing live schema, compare the implemented body directly with the
final submitted body and establish the verified applied chain and actual
database state. Prepare at most one SQL successor for the net changes required
for that database. Inspect any prepared successor and its application history
before reusing it. Reuse it only if it correctly implements the net delta;
matching schema identity and normalized CRC32 identify its intended body but
do not prove SQL correctness or application. Do not use SHA-256 for schema
matching. Update or remove a known unapplied prepared migration when needed,
preserving applied entries and avoiding conflicting chain children. Never
modify an applied migration. If application is uncertain, follow the recovery
rules above. Retain passing test results only while the tested migration,
relevant code, and requirements remain unchanged; rerun affected checks after
changes.

For a new database, create the initial migration that creates the empty
database, then, if SQL is needed, one successor to reach the final submitted
schema. The successor contains the schema metadata required by the 4sight-
managed migration design. If no SQL is needed after database creation, explain
why and retain the initial migration as the submitted target. On retry, validate
and reuse correct prepared entries and update or remove known unapplied entries
as above. Verify the resulting schema in an isolated database before applying
to the working project. Stop on ambiguous or conflicting state rather than
creating duplicate migrations.

For a deleted submitted schema, use its former path and last implemented body
from spec history. If its database was created, prepare a final retirement
entry; otherwise report that no retirement is needed. Record each prepared
target against the submitted change with
`4sight spec change implement agent migrate target`. On retry, update or reuse
a target only after verifying the chain and history. Reject internal database
deletion and ambiguous or conflicting database lifecycles. Check dependencies
and migration ordering. If safe implementation requires a schema change, stop
and explain the required spec change instead of inventing one.

## 4sight-managed migration design

This section governs 4sight-managed migrations for its internal databases and
for application working databases, regardless of application convention opt-out.
4sight migrates its internal databases from chains embedded in its binary.
Application runtime migration behavior is specified separately below.

Migrations are in charge of the schema state of the database by applying
sql files in sequence to align the db with the current implemented state of the code.

The schema spec can determine a single SQL script that can define the schema
from scratch.

However, the final perfect SQL is not known in advance.  There is an initial
schema applied to an empty database for the initial set of features, then a
series of sql changes to the schema as the program
matures and feature are added or taken away.  These changes are driven by
schema spec changes.  To update the db from empty to each successive version
of the schema, we call these "migrations".

### Schema changes without SQL

A live schema body can change without changing the required database structure.
The implemented spec pointer associates each live schema identity and body at
that pointer with the verified applied migration chain for its database. Resolve
identity and body through spec history and the applied chain through its
tracking records; migration headers identify the schema body a SQL entry was
prepared for, not necessarily the latest equivalent body. Advancing the
implemented pointer after verification records the new association. It does not
rewrite migration files or add an association file or migration entry. This
records the current implemented association, not a separate audit record of each
intermediate equivalence decision. Keep spec history and migration history.

The association is valid only when the applied chain and its schema are known
to satisfy the implemented body. For a pending change, compare that body directly with the final submitted
body and account for the actual database and any prepared chain entries.
Intermediate spec revisions do not require intermediate migrations. A checksum difference alone neither requires SQL nor proves that no
SQL is needed. Verify that the resulting database satisfies every submitted DDL
requirement, including inferred keys, indexes and enforceable constraints, and
that any remaining non-SQL requirements are handled by the application. A
location change does not by itself change DDL, but moving or initializing a
database can require separate application work. If the baseline, pending SQL,
actual state, or equivalence cannot be established, stop for reconciliation;
do not advance the implemented pointer on an assumption.

On retry, derive the same association from the implemented pointer and recorded
chain. A prepared but unapplied migration is not an applied association. Verify
its identity, contents and chain state before reusing it. Never alter an applied migration to update its schema metadata.

### file layout

#### migrations

Ordinary migration files are SQL scripts. A retirement migration is a separate
`.delete` chain entry with no SQL file, as specified below.

New migrations that implement a live submitted schema include these SQL line
comments at the beginning of the file, once each:

```text
-- 4sight-schema: <path relative to .4sight/schemas>
-- 4sight-schema-change: <submitted change ID>
-- 4sight-schema-crc32: <eight lowercase hexadecimal digits>
-- 4sight-schema-sha256: <64 lowercase hexadecimal digits>
```

The path and change ID identify the submitted schema body the migration is
intended to result in; resolve its stable file identity through spec history.
Compute IEEE CRC32 and SHA-256 over the UTF-8 bytes of that body after the spec
comparison normalization in spec design. Normalize line endings to LF, trim
trailing whitespace on each line, remove trailing empty lines, and end a
nonempty normalized body with one LF. An empty body has zero bytes. The CRC32
must agree with the submitted body's stored `ieee_crc32` when that checksum
was calculated from the normalized body; otherwise calculate it from the body.
SHA-256 is recorded as metadata and is not used for matching.

The initial migration that only creates an empty database and a retirement
migration do not represent a live resulting schema and must not claim these
checksums. Existing migrations without this metadata remain valid migration
chain members; their absent metadata cannot establish a schema match.

These sql migration files will live in `.4sight/migrations/` with `.sql` extension.

Each migration, including a retirement, has an id.

The id is a string of 8 numbers, the first 4 are incrementing based on the last
"submitted" id's first 4 digits but incremented by 1 (to give an easy to read
ordering) and the last 4 are a random number to help with collisions.  The id is
used for 4sight_migrations table ids and also for file names

On disk the filename has the id and also a parent to establish a sequence of patches.

Files in that dir, db_type example is "dolt", db_name example is "myapp":

- `<dbtype>_<dbname>/<id>-<parent_id>.sql`
- `<dbtype>_<dbname>/<id>-<parent_id>.delete` (retirement only)

The first migration is always
`00000000-00000000.sql` and creates the database. Use the existing files as the
baseline when adopting the convention. Legacy `current` and `submitted` links
are not authoritative; derive applied state from validated tracking history.

### Database migration state tracking

The `4sight_migration` database contains a tracking table per database. Its
schema specifies application and internal tracking records. `init` and `upgrade`
manage internal chains; `spec change implement agent migrate up` manages
application chains, including 4sight's own chains when it develops itself.
The spec database records each submitted change's targets. Runtime commands
never write internal migration SQL files to projects.

### Database-dependent command gating

Before a database-dependent operation, run a read-only preflight that validates
the embedded migration chain, its expected version, and the recorded history.
A complete matching history permits access. A valid older prefix requires an
explicit upgrade; block other database-dependent operations until the upgrade
completes. Missing, malformed, incomplete, unknown, divergent, or newer history
is an error and must not be treated as safe to initialize or upgrade. Do not
mutate databases during preflight. Keep help and usage available without
preflight. The upgrade operation runs the same validation, then may proceed
with a valid older prefix. Serialize validation and database access with
upgrades so a concurrent upgrade cannot invalidate a successful check. An
explicit initialization of a verified absent or empty target follows the
initialization checks below instead of this preflight.

### Removed databases

A submitted deletion of a managed application schema retires its database if
it was created; a
missing unsubmitted file alone does not. Compare implemented and submitted
schema identities and paths, including deleted bodies, rather than discovering
only existing files. A schema rename that changes database identity retires the
old database and introduces the new one. The internal `4sight_migration` and
`spec` databases cannot be retired through this mechanism; report a spec defect.

Represent retirement as a final migration in the old database's existing chain.
It is represented by a standalone `<id>-<parent_id>.delete` entry, with no
corresponding SQL file or user-authored SQL. The entry participates in the same
ID and parent chain rules as ordinary migrations. Reject
entries with duplicate IDs, an SQL file for the same entry, or children after
retirement. Apply all pending preceding migrations in order before retirement;
any required schema or data changes must be ordinary preceding migrations.
Keep the chain and its tracking table for audit and recovery. A retirement is
identified by database type, original name, and migration ID. A later database
with the same name must not reuse a retired chain or its recorded history;
stop and report the conflict until a distinct lifecycle is supported.

When applying retirement, move the database to a unique physical name of the
form `trashed_db_<unique id>_<original name>`, subject to backend name limits,
without overwriting any existing database. The original name must cease to
resolve to the retired database for applications, while its contents remain
available under the trash name. Record the retirement in the migrations db.
Use backend-supported operations that preserve database contents; if unavailable,
fail without destroying the database. Serialize retirement and garbage
collection for the project. Make the migration, physical move, tracking record recoverable across failure or interruption: retries must
recognize the same operation, never trash an unrelated database, and never
create duplicate records. If atomicity is unavailable, persist sufficient
intent before the move, reconcile each intermediate state on retry, and report
any state that cannot be safely reconciled for manual repair. Persist the
retirement intent, migration ID, and chosen trash name before moving. Record
completion in the retirement record only after the move is verified. Do not
record the retirement in the SQL migration history. Persist enough phase
information to resume each step idempotently. On retry, verify the tracked
operation and physical identity before recording completion; never repeat a
completed move. If the record or identity cannot
be reconciled safely, stop for manual repair. For an incomplete move,
if only the original exists, perform the move; if only the trash name exists,
finish recording it. If both exist or both are absent, stop and report the
unexpected state. Never claim a
retirement complete until all its effects are recorded.

## Application lifecycle

When the database convention applies, use the following lifecycle for the
application’s persistent databases unless it specifies a different migration
design or explicitly excludes migration support. Adapt operations to the application and backend. Application specs
identify each database, its location and access, and deployment requirements.

Use the SQL entries under `.4sight/migrations/<dbtype>_<dbname>` as the source
chain. Validate unique IDs and parents and one complete chain through the
version required by the build; reject missing, ambiguous, or divergent entries.
Do not use filename order or timestamps as the ordering authority. At build
time, embed the complete validated SQL chain through an explicit expected
migration ID in the application binary. The expected ID is the last embedded
entry required by that binary, not a value inferred from the working database.
A deployed application needs neither 4sight nor its source files.

The application owns a durable history for each database, recording the
unique migration ID, SQL SHA-256 digest, and application timestamp for each
successful entry. Specify its persisted structure and constraints in the schema
spec. Record the initial creation entry after creation and tracking setup
succeed. Creation may use backend-supported operations instead of executing SQL
against a nonexistent database, provided the results are equivalent.

Provide an explicit initialization operation for a verified absent or empty
target. It creates the database and history, applies and records the embedded
chain through the expected ID, and reports success only when complete. Define
backend-specific identity and emptiness checks before mutation. Do not
initialize over existing data or recreate missing tracking state. Report partial,
damaged, or unrecognized state as an error with recovery guidance. Serialize
initialization with upgrades and database access.

Before database-dependent operations, validate the embedded chain and expected
ID against the recorded history. A complete matching history permits access; a
valid older prefix requires an explicit upgrade, with instructions for the
operator. A missing, malformed, incomplete, unknown, divergent, or newer history
is an error, not evidence that initialization or a normal upgrade is safe. Keep
help and recovery operations available without this check. Serialize validation
and access with upgrades so a concurrent upgrade cannot invalidate the check.

Provide an explicit, repeatable upgrade operation. Under an exclusive lock,
revalidate the target, embedded chain, and history before mutation. Apply each
missing entry in parent order and record it exactly once. Preserve existing data
and include required transformations in migrations. Use atomic migration and
history updates when supported. Otherwise persist enough intent for recovery,
and stop for manual repair if the actual state cannot be established. Never
replay an uncertain entry or report a partial upgrade as successful. On failure,
report the database and last completed entry. Do not automatically upgrade at
ordinary startup.

4sight applies the source chain to its working database and keeps its own
history. Before the application uses that database, its history must agree with
the applied chain. During implementation, reconcile application history against
the verified 4sight history and actual database state after migrations are
applied. Record only entries established as applied, never those inferred from
a submitted target or embedded file. Make reconciliation repeatable and safe
after interruption. Stop for repair if either history or database state is
ambiguous or conflicting; do not replay migrations or invent records. Deployed
environments do not depend on 4sight bookkeeping.

Verify initialization on an isolated fresh target and upgrades from
representative prior versions containing data. Check schema, transformed and
preserved data, chain validation, histories, compatibility, locking, and
failure, retry, and repair behavior. Test coordination with 4sight's working
database history separately.
