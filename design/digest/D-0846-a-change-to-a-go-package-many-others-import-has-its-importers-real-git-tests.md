---
id: D-0846
title: A change to a Go package many others import has its importers' real-git tests run as several parallel scripts/integration.sh --packages calls, not one flai test --suite integration-changed, which takes every importer on one core
kind: decision
sources: [S-1104, S-1095, S-1092, S-1085, S-1235]
topics: [testing, go, code]
paths: [scripts/integration.sh, system-flow.yaml, scripts/flaiover-install.sh]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0846 A change to a Go package many others import has its importers' real-git tests run as several parallel scripts/integration.sh --packages calls, not one flai test --suite integration-changed, which takes every importer on one core

`flai test --suite integration-changed <paths>` runs the changed packages and every package that imports them, without `-short`, one package at a time on one core. No close-out runs it ([ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)), so a story's agent that wants those tests before the validating lane runs them itself. Two agents split the run:

- S-1104 changed `flai/internal/verify` and `flai/internal/serve`. From its Decisions (`wip/archive/agents/S-1104.md`): "The importing packages' real-git tests run in five parallel parts through `scripts/integration.sh --packages`, one core each. The single `flai test --suite integration-changed` run covers 47 packages on one core and was stopped before it finished."
- S-1095 used three parallel calls "since the operator asked for slow commands to be split" (`wip/archive/agents/S-1095.md`, Decisions). It gave them only the packages whose dependencies hold `internal/storygit` or `internal/upgrade`.

For scale, the single run took 14m5s for the six packages S-1085's run selected, and 16m31s and 17m36s in S-1092.

Each call takes one core, so the number of parts is the number of cores used, beside any other story's close-out. A package with few importers needs no split: S-1078's run on `flai/internal/releaseserver` took 1.7 s.

S-1235 split its run the same way, and two parts stopped because several parts installed flaiover's dependencies at once (`wip/archive/agents/S-1235.md`, Decisions). In a worktree each call of `scripts/integration.sh` first runs `scripts/flaiover-install.sh --if-needed`. So run that script once, and let it end, before the parts start side by side.

Sources: S-1235, S-1104, S-1095, S-1092, S-1085 (`wip/archive/agents/<story>.md`), S-1078 (`wip/archive/agents/S-1078.md`).
