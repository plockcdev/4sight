# 4sight spec change implement agent migrate target

Record the prepared target for a database against the current submitted change.
Accept the database type, database name, and target migration ID as arguments.
Require a pending submitted change and matching workspace and submitted specs.
Under the project lock, validate the chain, applied history, and target using the
database migration convention. The target must be on the chain at or after the
applied prefix. A retirement target must be final. Record the target without
applying migrations; repeating the operation with the same target is safe.
Allow replacing a target only after the previous target is established as
unapplied. Stop on ambiguity or conflicting state.
