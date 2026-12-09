---
id: D-0730
title: flai/internal/hostapi cannot import flai/internal/serve, so a checks run's state, which both read, lives in the leaf package flai/internal/checksstate
kind: decision
sources: [S-0921]
topics: [go, code, flai, kluster]
paths: [flai/internal/checksstate/checksstate.go, flai/internal/hostapi, flai/internal/serve/checks.go]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0730 flai/internal/hostapi cannot import flai/internal/serve, so a checks run's state, which both read, lives in the leaf package flai/internal/checksstate

S-0921 needed the checks run's state in two places: the host methods in `flai/internal/hostapi`, which give the board card its field, and flai serve's once-a-second look in `flai/internal/serve/jobwatch.go`, which tells the dashboard when a run starts and ends. `hostapi` cannot import `serve`, so the story moved the state into a new package both read.

From S-0921's narrative (`wip/archive/agents/S-0921.md`, Decisions):

```text
hostapi cannot import serve, so T-3906 moves the checks state into a new
package, flai/internal/checksstate; T-3907 reads it, so T-3907 now waits for
T-3906.
```

So code in `hostapi` that needs a checks run's state reads `flai/internal/checksstate`, not `serve`. Code that both need and that would make a cycle goes in a leaf package, as D-0672 does for the verify record and D-0714 for the checks refusal.

Source: S-0921.
