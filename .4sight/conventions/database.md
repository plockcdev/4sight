# 4sight convention - database

use file-backed Dolt database

Application should determine where the application db is stored, in
`$XDG_DATA_HOME/<appname>` or if not set, in `~/.local/share/<appname>` This is
separate from the spec management db that 4sight uses for development.

Use dolt without a daemon.

Open a "stdin" connection (or multiple if needed for parallelization) to dolt
process and keep it open for queries during process execution to avoid process
start costs.


When `conventions/database_migrations.md` is listed in `extra_specs.md`, its
application lifecycle applies. Application specs may override specific
requirements and should state each override clearly. Removing the migration
convention from the manifest opts out of that lifecycle independently of this
database convention. Opting out of application conventions does not change
4sight’s own database migration workflows.
