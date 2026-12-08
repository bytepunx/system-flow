---
id: D-0709
title: "A checks run's state file needs no lock: serve.Checks writes it whole with atomicfile, only the run writes it, and a cancel only touches the cancel file the run watches, so S-0884 dropped the process-wide checksMu"
kind: decision
sources: [S-0884, T-3742]
topics: [checks, kluster, go, code]
paths: [flai/internal/serve/checks.go]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0709 A checks run's state file needs no lock: serve.Checks writes it whole with atomicfile, only the run writes it, and a cancel only touches the cancel file the run watches, so S-0884 dropped the process-wide checksMu

S-0884's T-3742 replaced `serve.Dir`'s checks methods with `serve.Checks`, made by `ChecksOf(root)` for the project the run is for, and dropped the process-wide mutex `checksMu` that had guarded the state.

The state needs no lock for three reasons, all in `flai/internal/serve/checks.go`:

- `writeState` replaces `<story>.json` whole with `atomicfile.WriteFile`, so a reader sees the old state or the new, never a partial one.
- Only the run's own process writes its story's state.
- `Cancel` never writes the state or signals a process. It touches `<story>.cancel`, which the run watches and stops its own step on, then waits for the state to say the run ended.

A story that adds a second writer of a checks run's state, or makes a cancel write it, breaks that reasoning and needs a lock again. One that only reads the state, or adds a run per project, needs none.

- S-0884, Decisions: "T-3742 replaced serve.Dir's checks methods with serve.Checks (ChecksOf(root), Dir, State, Cancel, Run/RunWith/RunIn/RunAs, root taken from the store) and dropped the process-wide checksMu: the state is written atomically and only the run writes it."

Sources: the Decisions of wip/archive/agents/S-0884.md.
