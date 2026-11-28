# 4sight convention - database

use file-backed Dolt database

Application should determine where the application db is stored, in
`$XDG_DATA_HOME/<appname>` or if not set, in `~/.local/share/<appname>` This is
separate from the spec management db that 4sight uses for development.

Use dolt without a daemon.

Open a "stdin" connection (or multiple if needed for parallelization) to dolt
process and keep it open for queries during process execution to avoid process
start costs.


Schema migrations are manged by the application, see
`conventions/database_migrations.md` for details on how application db bootstrap
and migrations are handled.
