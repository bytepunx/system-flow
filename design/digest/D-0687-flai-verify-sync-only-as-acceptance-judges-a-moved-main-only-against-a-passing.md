---
id: D-0687
title: flai verify --sync-only --as-acceptance judges a moved main only against a passing report at the worktree's head, and never a behind-main stop that also changes a wip path the branch changes
kind: decision
sources: [S-0824, T-3552]
topics: [verify, acceptance, serve]
paths: [flai/internal/verify/behindmain.go, flai/cmd/verify.go]
date: 2026-11-29
status: absorbed
absorbed_by: "design/system/flai-cli.md#the-close-out-job"
asked_again: []
cited: [S-1010]
---

# D-0687 flai verify --sync-only --as-acceptance judges a moved main only against a passing report at the worktree's head, and never a behind-main stop that also changes a wip path the branch changes

ADR-0330 §1 has a rebase and resolve job's last check, `flai verify <story> --sync-only --as-acceptance`, pass over a moved main when the acceptance's `verify_behind_main` would send back no tier, judged "against the story's last passing report". S-0824, which built it, narrowed which report that is. Its narrative's Decisions say:

> T-3552: the last check judges only against a passing report whose commit is the worktree's head; any other report stops it as before, so a round whose commit step committed something runs another round. A behind-main stop that also changes a wip path the branch changes is not judged: that conflict needs a sync.

So a change to `verify.BehindMain` or to the `--as-acceptance` path keeps both limits: a report at another commit, or a `wip/` path both sides change, stops at sync as without the flag.

Sources: S-0824 (`wip/archive/agents/S-0824.md`, Decisions), T-3552; ADR-0330.
