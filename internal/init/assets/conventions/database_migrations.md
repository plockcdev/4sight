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

4sight stores each database's target migration ID with the submitted change in
its database and derives the current migration from applied history. Migration
files are the chain and SQL source; do not use filesystem migration pointers.
A schema change requiring no SQL retains the existing target. The migration ID
required by application code identifies the chain version built into that code.
4sight's migrations database tracks its own databases and application working
databases. A runtime application may manage a separate migrations database with
distinct histories for all its application databases; it does not depend on
4sight's bookkeeping.

When a new ID collides, generate another random suffix. If multiple entries
have the same parent, stop and reconcile the fork. Stop with a clear error when
the four-digit sequence is exhausted; never wrap or reuse an ID.

If an interrupted migration's outcome is uncertain, stop for repair rather
than replaying it blindly. Serialize migrations and database access, and
revalidate the history and target before applying changes.

The component responsible for an instance applies all SQL entries preceding a
retirement, then moves the database out of use without destroying its contents.
Record the retirement ID in the retirement record, separate from SQL migration
history, and make it safe to retry after interruption. Permanent
deletion is a separate, explicit operation. Each application specifies whether
its own retirement operation or its deployment process handles deployed
databases.
