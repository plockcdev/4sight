# Dogfooding 4sight

`.4sight/AGENTS.md` is written by init/upgrade from the embedded Go asset
`internal/init/assets/4sight_AGENTS.md`. Its specification source is
`.4sight/subcommands/init/assets/4sight_AGENTS.md`; make spec changes there, not
in the embedded copy or the generated `.4sight/AGENTS.md`.

4sight development will itself be managed by 4sight. When we say 4sight, we
generally mean 4sight the app, which manages development of itself and of app
repos. The app repos are source code repositories that builds an app, and 4sight
(which when talking about an app repo is the built 4sight binary) is used as a
tool to manage specifications and implementation. The app repo can build an
"app" which is run by end user.

Note we may have persistence management at each layer, 4sight repo, app repo,
and app. 4sight dbs live in both repos, it is important to recognize things that
are general purpose to both 4sight and app repos and handle the visibility
accordingly, and when something is internal to 4sight only.

NOTE: an application opting out of a convention does not change how 4sight
managed the database.

# 4sight - CLI Coding Agent

4sight is a WIP tool to bootstrap and manage a personal development project with
an internal lightweight ticketing system, opinionated coding conventions,
scaffolding for an agentically coded application, context management, feature
breakdown, and task execution of the breakdown.

## 4sight binary tool assists this repo

You must read .4sight/AGENTS.md which describes the 4sight management of this
repo.
