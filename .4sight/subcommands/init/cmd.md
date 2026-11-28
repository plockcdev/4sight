# 4sight init

Initialize a git repo to have source, schema, and specs managed by 4sight.

Bootstrap when the internal database location is absent or empty, even when
managed project files already exist. File setup must be safely idempotent.

Any failures should indicate the problem and a suggestion on how to solve.

Source paths are relative to the init command directory, target paths are
relative to the git repo root.

## Verify git root

Verify that the current directory is the root of a git repo. If not, then see if
we are in a git repo and instruct on where to run the init command. If not in a
git repo, then give user an example of how to initialize a git repo in a target
directory

## Preserve workspace changes

Do not require a clean working tree. Preserve unrelated files and changes; do
not stage or commit files as part of initialization.

## .4sight directory

Create target directory if missing.

## .gitignore

Add `.4sight/changes` to the target repository root `.gitignore` if it is not
already present. Preserve existing entries and do not add duplicates.

### 4sight Build-time migration assets

During implementation of `4sight init`, copy the migrations from the 4sight
source repo's `.4sight/migrations` directory to `internal/init/migrations`, then
embed that directory in the binary.

For each internal database, select the final migration ID that the binary's
implemented code requires. Copy the complete validated parent-linked source
chain through that ID into the embedded assets, including newly authored
migrations not yet applied to the working database. The expected ID
must match the last embedded migration. Do not infer the intended build version
from a target project's applied history or embed later migrations not implemented by this
binary. Internal migration assets are authoritative at runtime.

## Runtime spec database bootstrap

Before changing files or databases, inspect `.4sight/db`. If it is absent or
empty, bootstrap it, regardless of existing managed files. If it contains a
complete initialized installation, stop and direct the user to `4sight upgrade`.
If it is nonempty but partial, damaged, or unrecognized, stop without changing
it and report the location and recovery guidance. Never overwrite or recreate a
partially present internal database or tracking table.

Bootstrapping after database loss cannot recover prior spec history, reviews,
change pointers, application migration histories, or retirement records. Report
this limitation. Never infer application migration state from a fresh internal
database or replay migrations on an existing application database; require
restoration or explicit reconciliation of its history before migration.

When a user runs `4sight init`, initialize 4sight's internal spec database in
the target repo's `.4sight/db`:

- Initialize Dolt if `.4sight/db` is not already initialized.
  If the Dolt executable is unavailable, tell the user to install it. For other
  initialization failures, report Dolt's error and applicable recovery guidance;
  do not claim Dolt is missing. For example, a missing Dolt author identity
  requires configuring that identity before retrying.
- Apply the embedded `4sight_migration` migration SQL directly from
the binary, in migration order. Track applied migrations in the target's
`4sight_migration` database. The original chain creates ID-and-time tracking
tables before digest storage exists. Record successful entries in that format
until the chain adds digest storage; then backfill their digests from the
embedded SQL files and validate them. Record subsequent entries with their
digests. Do not declare initialization complete until every recorded SQL entry
has a validated digest. Preserve the original migration files.
- If the tracking table does not exist, apply the initial
`4sight_migration` migration first; it creates the table. Then record that
migration as applied.
- Record every successfully applied migration; if initialization is interrupted,
  report recovery instructions instead of treating a subsequent init as a fresh project.
- Do not invoke `4sight spec change implement agent migrate up`. That command manages the target
application's databases.
- Do not write internal migration files or filesystem migration pointers in
  the target repo. This bootstrap applies only to 4sight's internal databases.
- After all embedded 4sight_migration migrations have been applied and recorded,
do the same for the spec database.

## Additional spec manifest

Embed all convention files from the source project's `.4sight/conventions`
directory as 4sight-owned assets. Install them at the same paths in the target
project. On init, register each in the additional spec manifest. Upgrade
maintains the files and their registrations as specified by upgrade. Preserve
other manifest entries. Import convention and manifest changes together using
the same ownership, interruption, and workspace safeguards as the coding
suggestions.

Use the project identity rules in the spec design to identify 4sight developing
itself. Treat an ambiguous identity as an ordinary application without asking.
In ordinary applications, make `.4sight/conventions` and all its contents
readable and directories traversable, and remove all write bits. Preserve file
executable bits and unrelated permissions. Do not apply these restrictions
when 4sight develops itself.

Serialize convention updates and permission changes. Temporarily grant the
permissions needed for writes, including spec export, and restore restrictions
before reporting success, even if content did not change. After failure or
interruption, restore restrictions when safe; on retry, reconcile incomplete
operations before reporting success. Report permission and recovery failures
with the affected path and repair guidance. Do not follow symlinks; stop and
report unsafe or ambiguous entries without modifying their targets.

These permissions discourage accidental edits; they do not give 4sight
exclusive write access. The owner, privileged processes, and other processes
running as the same user can change them.

Before any mutation, check `.4sight/extra_specs.md`. If it exists and cannot be
established as a live file tracked at the workspace pointer, fail with the path
and guidance to move the app-managed file aside. Do not overwrite it, even if it
is empty. If absent, create it with an entry for `coding_suggestions.md` and
import both files as managed specs during bootstrap. If already tracked, preserve
its other entries and ensure that entry is present. Do not infer
prior tracking after database loss; require the existing file to be moved aside.

Before creating a new manifest, durably record creation intent and retain
independent evidence that identifies the file created by this operation. For
example, create a private staging file containing the intended manifest and exclusively link it to the
manifest path. Never replace an existing path. On interruption, use the intent
and evidence to establish that the manifest is the same unmodified file with the intended contents
created by the operation; if ownership or state is ambiguous, stop and give
manual repair guidance without claiming or changing the file. Preserve the
existing rules for partial or damaged databases: evidence of file ownership
does not authorize recreating or replaying database state. Once the file is
tracked, remove the evidence and intent safely; an interruption during cleanup
must be safe to diagnose and retry.

## Write Embedded Assets

In 4sight code, create symlinks in a `4sight` directory under the init
implementation directory pointing to the files in the assets directory, and then
embed the directory into the 4sight binary.

Leverage the asset contents as instructed, source comes first:

### root_AGENTS.md

search for exact match old (not current) versions of the content and remove,
when comparing, trim each line of begin/end whitespace from both

contents of this asset file should appear only once at the end of the repo root
AGENTS.md, if missing, add it, remove duplicates

track older versions in the embedded directory as copied files for reference,
copying over only when updated in assets. naming is an impmlementation detail

### 4sight_AGENTS.md

overwrite as AGENTS.md in the .4sight directory

### coding.md

If `.4sight/coding.md` does not exist, create it from this asset; otherwise
leave it alone. It is user-owned.

### coding_suggestions.md

Overwrite `.4sight/coding_suggestions.md` with this 4sight-owned asset. Its
standards apply only as directed by `coding.md`, subject to overrides there;
registration alone does not make them applicable. Preserve
existing `coding.md` files, including those created by older versions; do not
insert a reference into them.

Updated suggestions apply to subsequent work. Updating them does not by itself
require refactoring existing code.

## Import Specs

After bootstrapping a new database, import any existing supported specification
files and tracked text assets from disk using `4sight spec change import`, so
the workspace database reflects them. This recreates the current workspace from
the files; previous database history cannot be recovered by the import. 

