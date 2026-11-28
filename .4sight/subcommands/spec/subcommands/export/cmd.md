# 4sight spec export `<subcommand ...>` `<filename>`

exports the named spec for `<subcommand ...>` to `<filename>` from the database

For example, to export the command spec for the command `spec export`:
`4sight spec export spec export cmd.md`

Export also restores tracked text asset files at their current paths from the
database. Follow the inherited spec design for text asset contents and path
discovery, and the schema spec for current path and deletion semantics. Deleted
files are not written. Exporting a deleted file as
a spec is an error.

A single project-root-relative `.4sight/` file path is also a valid locator for
the live manifest or an additional spec at the workspace pointer, including an
additional spec in a nested directory. Restore its workspace body at that path.
Reject paths that do not identify the live manifest or an additional spec.
Existing command locators remain supported.

When exporting a convention, apply the convention permission and recovery
rules specified by init.
