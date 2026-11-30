# 4sight convention - database

use file-backed Dolt database without a background daemon.

Users should commit the Dolt database files alongside application changes.

Application should determine where the application db is stored, in
`$XDG_DATA_HOME/<appname>` or if not set, in `~/.local/share/<appname>` This is
separate from the spec management db that 4sight uses for development.

Open a "stdin" connection (or multiple if needed for parallelization) to dolt
process and keep it open for queries during process execution to avoid process
start costs.

Opting out of application conventions does not change 4sight’s own database
migration workflows.
