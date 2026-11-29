# Spec design

We will manage code specifications in the spec database.

Currently supported code spec docs, all found in the `.4sight` directory:

- code specs in ./main/ and in subdirs of the various `subcommands` directories
  - design.md - inheritable design across subcommands
  - cmd.md - specific to 1 command
  - coding.md - inheritable coding standards across subcommands
- schema specs only in `.4sight/schemas` directory
  - `<db type>_<db name>.md` - e.g. `dolt_myapp.md`

whenever "design specs" are mentioned, it means the above list. Text assets
under an `assets` directory owned by a command or subcommand are also tracked in
the shared spec history, but are not design specs. Binary assets are not tracked
in the spec database.

The user-facing spec usage documentation must explain the specification path
conventions in the inherited top-level design, including program-wide, main
command, nested subcommand, and schema spec locations, with examples that help
users find and author the appropriate files for their own application. Use
generic application examples, such as a `build` subcommand or a `myapp`
database, rather than 4sight-specific subcommands or database names.

## Additional program-wide specifications

`.4sight/extra_specs.md` is a 4sight-managed specification manifest. It is
always a managed spec, including when empty. Each nonempty line is a Markdown
list item containing one backtick-quoted path relative to `.4sight/`, for
example a list item containing `audio-formats.md`. Blank lines are allowed; no
other content is allowed. Paths must name Markdown files within `.4sight/` and
satisfy the schema spec path constraints. Reject duplicates, built-in specs,
text assets, the manifest itself, directories, symlinks, and paths outside
`.4sight/`. A listed file must exist and be a regular file. Report invalid
entries and their causes.

Treat listed files as program-wide code specs subject to the inherited
applicability exception, with the same comparison, history, review, submission,
export, and implementation treatment as other code specs. The manifest and its
entries are resolved at each change pointer from tracked bodies, not from the
current disk manifest when reading history or submitted specs. Import additions
and removals of membership and file bodies together; removing an entry records
the file's removal from managed specs but does not delete the disk file. A later
re-registration creates a new file identity. Sync checks compare both membership
and content against workspace state. Report an invalid manifest or missing
listed file and stop import, sync-check, review, submission, and implementation
prompt generation until corrected. Manifest changes and added or removed specs
appear in the composite diff and receive file reviews. List all live additional
specs in author, review, and implementation prompts and instruct agents to read
them as applicable.

## Output for "agent prompt" commands

These commands are for author, review, and implementation.

First print the design documents paths, with the lead-in “These design
document paths inform implementation:”. This list includes additional design
documents listed in `extra_specs.md`, which may include the conventions. This
list should not include schema specs.

Do not list assets in the code spec list. Instruct the agent to inspect text
asset changes in the composite diff and read relevant text asset files from
disk.

Inline the top level design.md and coding.md documents (with markers).

Text assets are omitted from that list. The composite diff should include any
text asset changes, and every changed text asset receives a file-level review
entry.

Print schema specifications after the design documents, grouped by database
type, under the lead-in “These database schema specifications define persisted
data:”. Include each schema body in its group.

Provide the command's composite diff path and instruct the agent to read the
diff and the full current bodies of changed specs. Use the diff to identify
removed and renamed paths, which may have no current body. Instruct the agent to
read applicable parent design and coding files, directly applicable specs,
requirements dependencies, and additional program-wide specs as applicable. When
a higher-scope design changes, evaluate affected descendant designs for
alignment. Select additional context from the saved request for authoring and
review, and from the user's request for scoped implementation, even when the
diff is empty. Commands may add context and instructions needed for their
workflows.

## Requirements-document references

Specs can refer to documents through Markdown links or backtick-quoted
project-relative paths. Authoring, review, and implementation agents interpret
the surrounding context to identify requirements dependencies, distinguishing
them from examples, output paths, and other mentions. Inspect each dependency
and verify it is a managed spec at the applicable pointer or a tracked text
asset, as appropriate. An existing local file alone does not establish that its
contents are managed.

These checks are performed by agents; sync-check, submission, and implementation
prompt generation do not parse references or independently enforce reference
completeness.

## 4sight-owned coding suggestions

`.4sight/coding_suggestions.md` is a 4sight-owned managed spec. It applies only
as directed by `coding.md`, subject to project overrides. Authors, reviewers,
and implementers consider its effect on applicable standards. Put
project-specific overrides in `.4sight/coding.md`; do not edit the generated
suggestions to customize a project. Init and upgrade maintain the suggestions
and its manifest entry. Do not remove the entry merely because `coding.md` does
not reference the suggestions.

## Identifying the project during implementation

To decide whether a project is 4sight developing itself, compare the Git
repository root directory name with the repository name from the `origin` fetch
URL. For the remote name, remove a trailing slash, take the final URL or
SCP-style path component, and remove an optional `.git` suffix. Compare names
case-insensitively.

- If both names are `4sight`, identify the project as 4sight developing itself.
- If neither name is `4sight`, identify it as an ordinary application project;
  the two names do not need to match.
- If exactly one name is `4sight`, or either name cannot be determined
  unambiguously, the project identity requires an explicit user answer: 4sight
  itself or an ordinary application.

Do not infer identity from database names or change Git configuration or the
repository directory to affect the result. Names select the implementation
workflow; they do not prove repository authenticity.

## Bodies

Spec bodies on disk when compared to db body should be compared after line
ending normalization, trimming trailing whitespace on each line, and removing
empty lines at the end of the document. Text asset bodies are compared exactly,
including line endings, trailing whitespace, and final newlines.

File absence on disk means deletion; a present empty file is live. The schema
spec for 4sight's spec database defines how this state is stored.

Discover files recursively under command and subcommand `assets` directories,
preserving nested paths. Classify a file as a text asset only if its bytes are
valid UTF-8, contain no NUL, and contain no Unicode control characters except
TAB (U+0009), LF (U+000A), and CR (U+000D). Text asset symlinks are errors.
Treat all other asset files as binary and ignore them during discovery, import,
export, and sync checks. The stored path model and file identity rules follow
that schema spec. Schema specs are located and named using the conventions
above.

Import detects likely renames and copies using line-based similarity. Split the
compared text into lines after applying the file type's comparison rules, then
score a pair as `1 - (added lines + deleted lines) / max(old line count, new
line count)`, with a minimum score of zero. Do not infer relationships between
two empty files. A candidate must score at least 0.60. Automatically associate a
rename only if its score is at least 0.10 higher than every competing candidate
for either path. Otherwise retain delete/add identities and report the
candidates. Detect copies by comparing a new file with all existing files that
remain present, as well as files being renamed. A copy always gets a new file
identity. Record the unique best copy source in `related_file` and its score
when it is at least 0.10 higher than every competing source; otherwise report
all qualifying sources and scores without selecting one. One source may be
related to multiple copies. Similarity and relationship are reviewable metadata,
not content identity.

## Resolving bodies and file changes for a change pointer

Whenever resolving a body or file change for a target change pointer, search the
pointer's change ancestry. For each file with a file change on that ancestry,
use only its latest file change on the ancestry and the body associated with
that change.

## Change pointer lifecycle

The workspace pointer tracks spec edits that can be reviewed and should line up
with the workspace except for unimported specs.

The submitted pointer tracks the latest spec change accepted for implementation.
Code specs, schema specs, and tracked text assets share the same change history
and submission; submit captures their workspace bodies together.

The implemented pointer tracks the latest submitted change whose implementation
is complete.

File identity, path history, deletion, and copy provenance follow the schema
spec for 4sight's spec database; discovery and rename/copy detection follow the
inherited spec design.
