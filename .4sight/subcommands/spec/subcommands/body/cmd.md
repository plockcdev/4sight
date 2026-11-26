# 4sight spec body `<id-xxx>` `<spec file locator>`

Renders a change body identified by the change id as first argument
and the spec file locator as second argument

The locator is the space delimited subcommands then space and the file name, eg:
`mysubcommand design.md` or `main cmd.md`

A single project-root-relative `.4sight/` file path is also a valid locator for
the manifest or an additional spec, including one in a nested directory. Resolve
its path and membership at the requested change, so historical paths remain
addressable. Reject paths that did not identify the manifest or an additional
spec at that change. Existing command locators remain supported.
