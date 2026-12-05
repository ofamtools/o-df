# Changelog

## Unreleased

- **Every o-df verb is a run in mtm's run log.** From the CLI, the TUI, `mtm o df` or an o-df action in mtm, each verb becomes one run record on mtm's Runs page with its full output, exit status, start and finish, the path it was about and the culprits it named (Subjects); when mtm started the command (`MTM_RUN_ID`), o-df adds to that run instead of writing a second one. The rerunnable argv drops confirm-bypass flags (`--yes`, `-y`, `--apply`), so a rerun of a destructive verb asks again (or cancels when there is no terminal); the output starts with `ran: <argv as typed>`. `df.culprit.trim` can run from mtm and asks first. Opt-out: `run_log: []` in the culprits file (default `["mtm"]`; nothing is logged when mtm is not installed).

## v1.4.0

- Deps: ochazuke v1.31.0 (from v1.0.0); oden stays at v1.1.0. The help window's binding filter no longer reads `Binding.Hidden` (removed in ochazuke v1.26). New `TestHelpWindowMoves` opens `?` and checks `j` and `G` scroll it (they did; the window keeps its own offset and has no `/` filter).
- Fixed: `Version` is a `var` set by `-ldflags "-X main.Version=..."`, defaulting to the build's module version or VCS revision, not the constant `0.2.0`.
