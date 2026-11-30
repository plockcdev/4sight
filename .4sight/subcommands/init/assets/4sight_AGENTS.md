Do not treat CHANGELOG as a spec input

# 4sight spec driven implementation management of program

## Specification layout

Always read `.4sight/design.md` before working in the project. It describes the
overall program design.

4sight is intended to manage application schema specifications and migrations.

The spec authoring and implementation prompt commands can establish the schema
and provide guidance on bootstrapping the working database. Do not assume this
automatically migrates deployed databases or existing local data; discuss a
one-off import tool when needed after database setup and before using the
application. Users should commit the Dolt database files alongside application
changes. Do not assume `git reset` safely restores database state; a Git-based
database rollback mechanism is deferred.

Database schema specifications live in `.4sight/schemas`. Other specifications
describe the program and its commands:

- `.4sight/design.md` and `.4sight/coding.md` contain the overall product design
  and coding standards.
- `.4sight/conventions/*.md` contain 4sight-provided implementation conventions
- `.4sight/extra_specs.md` lists additional managed specs. Read and apply each
  listed spec when relevant to the task.
- `.4sight/main/` contains specs for the command invoked without a subcommand.
- `.4sight/subcommands/<name>/` contains specs for a subcommand and may contain
  another `subcommands/` directory for nested commands. A subcommand exists only
  if its directory contains `cmd.md`.
- A command's `cmd.md` specifies its arguments, environment variables, flags,
  behavior, and output. Its optional `design.md` and `coding.md` describe
  command-specific design and standards. Read applicable parent design and
  coding files along the command path.
- `.4sight/schemas/` contains database schema specs, such as `dolt_myapp.md`.
  These are authoritative for persisted data structure, meaning, relationships,
  constraints, and DDL requirements. Include constraints even when the database
  cannot enforce them; the application must enforce those that apply to its
  operations. Code specs rely on schemas rather than restating them, and
  reviewers and implementers must read the applicable schemas and ensure the
  implementation satisfies them. Schema specs describe the logical model; SQL
  DDL by convention belongs in migration files. Operational choices can be by
  provided convention but ultimately are dictated by application design. Code
  design specs may describe database usage but must not contain SQL DDL or
  statements.

The 4sight implement prompt governs standard help and usage commands. Do not
restate those behaviors in app command specs; specify any command-specific
requirements instead.

The `.4sight/main/` directory contains the command invoked without a
subcommand. For example, `.4sight/subcommands/build/cmd.md` describes a `build`
subcommand. Discover, track, compare, and include these specs in implementation
prompts like other code specs.

# 4sight conventions

Implementation conventions, such as managing persistence, to help with rapid app
development are encoded into conventions and stored in `.4sight/conventions`.

The file title indicates the subject of the convention, read it and follow the
convention when the subject is likely relevant to task at hand.

These are active by default by being added to extra_specs.md by 4sight. An app
wanting to override as aspect of a convention can describe alternative behavior
in coding.md. To eliminate a convention at the file level, remove the file
reference from extra_specs. New conventions from 4sight will be automatically
added to the list in extra_specs.md

The conventions are not to be edited by application developer, changes will be
lost during init/upgrade.

# Handling schema or code direct change requests

When directly asked to implement something without an explicit request to
implement the spec, check the submitted specs unless the affected code has been
specifically excluded from 4sight management. If the submitted specs cover the
request, run `4sight spec implement prompt` and follow its instructions for the
requested scope. Otherwise reject the implementation request and explain that
the relevant spec changes must be submitted first.

# Implementing Specs

When asked to implement the spec, including an explicitly code-only or
schema-only request, run `4sight spec implement prompt` and follow its
instructions for the requested scope.

Do not change or import code or schema specs during implementation.

# Handling User request for spec review

Before a requested spec review, check for un-imported spec changes. If any
exist, stop and tell the user to import them or reset the workspace specs.

When the user requests a spec review, run `4sight spec change review agent
prompt` and follow the instructions.

If the current workspace change already has a review and the user asks for a
review, stop and tell them a review already exists. Ask them to request a
re-review explicitly. When they request a re-review, run `4sight spec change
review agent prompt` and follow the instructions for a new numbered attempt.

After saving a review, show the user the change ID, review attempt, readiness,
and the full change-level review text, and follow the review prompt's
instructions for discussing findings. Include the command `4sight spec change
review show <change-id> <attempt>` for the complete saved review. Apply this
guidance to reviews following spec change requests too.

# Handling spec change requests

Before handling a spec change request, check for un-imported spec changes. If
any exist, stop and tell the user to import them or reset the workspace specs.

When the user requests a spec change, including a code-spec change, a
schema-spec change, or both, run `4sight spec change request <prompt>` with
their request. Then run `4sight spec change author agent prompt` and follow its
instructions. A change request that affects both code and schema specs should
include both in the same authoring workflow.
