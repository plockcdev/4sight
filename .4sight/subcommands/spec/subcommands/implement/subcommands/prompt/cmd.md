# 4sight spec implement prompt

Called to generate a prompt for implementing a submitted change, including its
schema migrations, code, and migration application.

## Check Change State

Read the current change pointers.

### Check matching

If the specs in workspace does not match current workspace changes (the last
body of each file going up the change stack), then abort and tell end user to
import or sync the files.

### Check submitted vs workspace pointer

If the submitted and workspace pointers are different, abort and tell the user
the changes and their summaries since the submitted pointer, and that they can
submit.

### Check implemented vs submitted

If the implemented and submitted pointers are the same, report that there is no
pending submitted change to implement. Still provide the scoped direct-request
instructions below so an agent can use them when applicable; otherwise stop. For
a scoped direct request, provide an empty composite diff when the pointers
match.

## Output

Each subheading describes an aspect of the needed output, assume any
instructions are directed to the implementing agent.

### Check Spec Problems

If a requirement is in the wrong specification, report it as a spec issue; do
not move or edit it during implementation.

If code spec has logic problems, schema has issues such as integrity or
performance, code mismatches schema, or you cannot reasonably infer proper
behavior, then stop and indicate the issues, then give them your recommendations
on how to solve, including how to work with 4spec commands. Provide file and
line numbers but also give a search string to locate because if they edit the
line numbers will be outdated.

### Identify the project

Determine the project identity using the inherited spec design. Tell the agent
if this is 4sight developing itself or a managed application.

### Scoped direct requests

When the user requests implementation without explicitly requesting spec
implementation, instruct the agent to verify the request obeys the relevant
"submitted" pointer's code and schema specs. If they do not cover the request or
if agent can determine the change should be entered as design instead of just an
implementation decision, reject the entire implementation request and explain
that the relevant spec changes must be submitted first, otherwise continue.
Implement only the requested scope and verify it against the governing specs,
even if submitted and implemented pointers match. Follow applicable coding
standards and do not edit or import specs.

Do not mark a submitted change implemented unless all of its required work and
verification are complete. If the scoped work depends on a pending schema
migration or cannot safely be separated from other submitted work, stop and
report the dependency instead of applying partial migrations or expanding scope.
For this scoped path, do not follow the full implementation task list below; the
explicit code-only and schema-only restrictions still apply.

### Implementation task list

Instruct the agent to make and maintain a task list for the applicable steps
below. Use a durable task tracking system if one is available, so progress
survives interruptions. Mark a step complete only after it succeeds. On
resuming, check actual files, migration history, and test results before
proceeding; do not assume a task's recorded status proves the work is complete.

Do not edit or import specs during implementation.

Inspect migration state.

If an internal 4sight upgrade predating this change is needed to access the
project, stop and report the dependency; do not upgrade the working project
during preparation or testing. Use isolated test projects and databases and stop
if the requested scope cannot be performed safely.

### Prepare migrations

Instruct the agent to prepare all migrations needed for the submitted schemas
before changing code, following the database migration convention's Migration
authoring section for how to determine, prepare, validate, reuse, and record
targets. Do not apply these migrations during preparation.

### Full implementation

Instruct the agent to carry out these steps in order:

1. Prepare the migrations as prescribed by the database migration convention,
then make the required code changes. Do not apply new migrations to the
working project during preparation, coding, or
testing. Configure test projects, database endpoints, tracking records, and
targets so tests cannot change working state. 2. When migrations change, apply
the target chains to fresh isolated databases and run relevant new-code tests.
Also test upgrades from representative prior databases with histories and data.
Check schema and data preservation, tracking, ordering, new-code behavior, and
failure and retry or repair behavior as appropriate. Fix failures and rerun
affected checks. For a code-only change with no migration, run relevant code
checks instead. 3. Once checks pass, run `4sight spec change implement agent
migrate up` to apply the prepared application migrations to the working project.
Verify histories and targets. If the application specs require an
application-owned migration history, reconcile it with the verified 4sight
history and actual database state as specified before using the working database
or completing implementation. Stop for repair if reconciliation is unsafe. For
4sight developing itself, run the new source with `go run ./cmd/4sight spec
change implement agent migrate up` from the project root, then use `go run
./cmd/4sight` for verification and completion. Do not run `4sight upgrade` for
these application migrations. If project identification required a user answer,
provide it to the migration command on standard input as described in its spec.
If the transition cannot be performed safely, stop and explain the staged
rollout needed. 4. Run `4sight spec change implement agent done` only after all
required work and verification succeeds, including no-SQL schema equivalence and
any application work required by the submitted specs. On failure, stop, report
partial results and repair needed, and do not mark the change implemented.

If testing, deployment, or migration cannot safely follow this order, stop and
explain the required staged rollout. Verify application tracking-table creation,
internal upgrade gating, and migration ordering when implementing this behavior.

### Code-only implementation

For an explicitly code-only request, do not generate or apply migrations. If
code requires a pending migration, stop and report the dependency. After code
verification, run `4sight spec change implement agent done` only if all other
required work is complete; otherwise report the remaining work.

### Schema-only implementation

For an explicitly schema-only request, prepare migrations using the database
migration convention's Migration authoring section,
report what remains pending and how it will be applied during full
implementation, and stop. Do not apply migrations or mark the submitted change
implemented. For 4sight's own internal databases, explain that a newly built
binary must embed and validate the complete new chains before it can use them.

### Code instructions

Remove command implementations whose cmd.md specs no longer exist. Update
command routing, help, and usage accordingly.

### Command Help

Update the help when the subcommand structure changes such as changed arguments,
new or removed subcommands.

Help is also shown for "--help" after any subcommand or the main command with a
clean exit code. When help argument is used, any other data argument causes an
error return code (still howing the help because it's a syntax error).

When a subcommand has no data arguments, then infer the need for a help
subcommand, it does not need a cmd.md specification. This subcommand should not
have an error exit.

The help should list all the available subcommands, options, and arguments which
includes the top-level usage command and the --usage flag, but not contents of
any USAGE docs. Do not list a usage subcommand under other commands.

Help is shown for any argument syntax issues. Usage / Semantic argument issues
do not show the help, but should provide enough context about the error that an
agent can work to fix the arguments.

### Usage

Maintain a docs/USAGE.txt file. It should describe in a minimal amount of words
how to use app in the most straightforward manner. The docs/USAGE.txt is
different than help, it is not a list of all subcommands, options, and
arguments. It should instead give example use of the tool and describe when to
use it.

Instruct the agent to explain design principles and conventions from the app's
specifications when users need them to understand how to use the app. Place each
explanation in the relevant usage document and keep it concise and practical,
with examples where helpful.

Also maintain `docs/USAGE_<subcommand>.txt` files for each subcommand
(recursively)

Provide a "usage" subcommand only at the top level. Support the --usage flag on
the main command and every subcommand. Each prints the relevant usage file. Do
not provide nested "usage" subcommands. If a usage argument is present, then any
other data arguments or flags are an error (show help).

Embed the usage docs into the application

## Shared code implementation checks

At the end of implementation, instruct the agent to ensure that each current
4sight internal database migration ID is built into the binary as an embedded
string available to the shared startup check, and that the embedded migration
chains include all migrations through those IDs.
