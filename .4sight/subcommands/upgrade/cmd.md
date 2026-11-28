# 4sight upgrade

Upgrade an existing initialized project to the running binary's internal database
version and refresh repeatable managed setup. This command takes no arguments.
It is safe to repeat, including when already current. Never initialize a new or
partially initialized project, recreate a missing internal database or tracking
table, or apply application database migrations. On an uninitialized project,
instruct the user to run `4sight init`; on partial or damaged state, stop and
report recovery guidance without mutation.

Validate both embedded migration chains, expected IDs, and both recorded
histories according to the shared preflight. A valid older complete prefix is
eligible for upgrade; an unknown, divergent, incomplete, newer, or otherwise
invalid history is an error and must not be changed. Serialize with other
upgrades, app migrations, and commands accessing internal databases; revalidate
under the lock before mutation. Apply missing embedded internal migrations in
order, first `4sight_migration`, then `spec`, recording each successfully applied
ID. Use atomic migration and tracking updates where supported. Otherwise report
that a failure may require repair, stop, and do not claim success; retry only when
the recorded and actual state can safely be reconciled. Preserve application
migration records, except for the digest backfill described below; do not alter
application databases, app migration files, or their submitted targets.
Internal history is authoritative in `4sight_migration.4sight_migration` and
`4sight_migration.spec`; compare it with embedded chains, not symlinks. Do not
write internal migration SQL files or create internal symlinks.

Ignore legacy filesystem migration pointers; applied history is authoritative.
When adopting existing histories without digests, use the shared database
migration convention and verified embedded chains. Before digest-aware preflight,
under the project lock, validate each legacy history by ID as a complete prefix
of its chain. Stop on a missing, unexpected, or conflicting entry. Add digest
storage in a form that accepts legacy records, then backfill each recorded SQL
entry from the truthful chain bytes without replaying it. Validate the resulting
digests before enforcing the required digest and continuing the upgrade. Include
internal histories and application working histories, using source chains for
application databases. If an application's chain is unavailable or its history
cannot be reconciled, stop with repair guidance. Make each stage repeatable and
never replace an existing digest that differs from its SQL file.

Before backfilling an application history, reconcile any legacy retirement ID.
Legacy application tracking tables can contain a retirement ID. Verify that it
names the final `.delete` entry and matches the retirement record. Remove that
ID from SQL history only after verifying the retirement record; preserve that
record. If the entry, history, or record disagrees or is ambiguous, stop for
repair. Do not calculate a SQL digest for a retirement entry.

Before any mutation, check the additional spec manifest using the init
ownership rule. If the manifest has never been tracked and is absent, create it
with the entry required by init. If it has been tracked but is absent, stop
and direct the user to restore it or resolve its deletion through the spec
workflow. If the tracked manifest has unimported edits, stop and direct the user
to import or restore them. Preserve existing entries and add the suggestions
entry required by init if missing.

For each embedded convention, add its manifest entry only when first introducing
it. Use workspace ancestry to distinguish a previously registered convention
whose entry was removed from one never registered. Preserve a removed entry as
an opt-out, even while updating its file. If history or an existing file makes
first introduction ambiguous, stop with repair guidance rather than activate it.
A user can re-register an opted-out convention through the spec workflow.

Update the 4sight-owned suggestions and conventions from the embedded assets.
Record resulting manifest, suggestions, and registered convention changes in
one workspace spec change when any differs from its workspace body. Updating an
opted-out file does not register or import it. Do not import other disk
edits or change submitted or implemented pointers. Preserve prior reviews and
history; a prior review does not review the new change. Report any workspace
change created. Serialize and revalidate these checks before mutation. Use
durable intent and sufficient evidence to recover after interruption between
file creation or updates and recording the change. On retry, recognize completed
steps and do not duplicate the workspace change or claim an unrelated manifest.
If ownership, contents, or the recorded outcome cannot be reconciled safely,
stop with manual repair guidance.

After successful migration, apply the repeatable setup rules of `init`: ensure
`.4sight/changes` is in `.gitignore`, maintain the managed root AGENTS section,
overwrite `.4sight/AGENTS.md` with its current managed asset, and create
`.4sight/coding.md` only if absent. Preserve unrelated content. Do not import
other specs or reset workspace, submitted, implemented, or review history. Do not stage
or commit files. If maintenance fails, report what succeeded and what needs repair;
a retry must be safe. Report whether migrations and managed files changed.

The binary embeds internal migration chains through its expected migration IDs;
use the build-time migration assets described by `init`. Help and usage explain
when to use `init`, `upgrade`, and `spec change implement agent migrate up`.
