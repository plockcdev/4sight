# 4sight convention - database

use file-backed Dolt database

Application should determine where the application db is stored, in
`$XDG_DATA_HOME/<appname>` or if not set, in `~/.local/share/<appname>` This is
separate from the spec management db that 4sight uses for development.

Use dolt without a daemon.

Open a "stdin" connection (or multiple if needed for parallelization) to dolt
process and keep it open for queries during process execution to avoid process
start costs.


When the database migration convention is also active, the application follows
its application lifecycle unless it specifies a different migration design or
explicitly excludes migration support. Removing the migration convention from
the additional spec manifest opts out of that lifecycle independently of this
database convention. Opting out of application
conventions does not change 4sight’s own database migration workflows.
