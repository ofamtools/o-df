# Changelog

## Unreleased

- Deps: ochazuke v1.31.0 (from v1.0.0); oden stays at v1.1.0. The help window's binding filter no longer reads `Binding.Hidden` (removed in ochazuke v1.26). New `TestHelpWindowMoves` opens `?` and checks `j` and `G` scroll it (they did; the window keeps its own offset and has no `/` filter).
- Fixed: `Version` is a `var` set by `-ldflags "-X main.Version=..."`, defaulting to the build's module version or VCS revision, not the constant `0.2.0`.
