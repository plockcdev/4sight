# Guidelines when changing design

Determine the scope of the request: is it for a specific command behavior, a app
wide data representation change, or a component level?

When updating the design/coding/schema/etc., choose file(s) of the appropriate
scope to edit Always _read_ the parent scoped design docs, and the schema design
to ensure changes are aligned.

Do not write to design of higher scope unless specifically given that scope.

If asked to edit a higher scope design document, all design docs underneath that
design doc must be evaluated for change as they need to obey the higher level
design.

A mismatch of an edited design file to a parent scoped design file should be
called out in review, even when not introduced.

## References to requirements documents

Specs can refer to documents through Markdown links or backtick-quoted
project-relative paths. Authoring and review agents interpret the surrounding
context to identify requirements dependencies, distinguishing them from examples,
output paths, and other mentions. For a dependency, inspect the referenced
document and verify it is included among the managed workspace specs or tracked
text assets, as appropriate. An existing local file alone does not establish
that its contents are managed.

When authoring, register an eligible omitted program-wide requirements document
in the additional spec manifest when appropriate; resolve missing documents or
explain an unresolved dependency. When reviewing, report a missing or unmanaged
requirements document and mark the change not ready. These checks are performed
by agents; sync-check, submission, and implementation prompt generation do not
parse references or independently enforce reference completeness.

## 4sight-owned coding suggestions

`.4sight/coding_suggestions.md` is a 4sight-owned managed spec. Authors and
reviewers consider its effect on applicable standards. Put project-specific
overrides in `.4sight/coding.md`; do not edit the generated suggestions file
to customize a project. Init and upgrade maintain the suggestions and its
manifest entry as specified by those commands. Do not remove the entry merely
because `coding.md` does not reference the suggestions.
