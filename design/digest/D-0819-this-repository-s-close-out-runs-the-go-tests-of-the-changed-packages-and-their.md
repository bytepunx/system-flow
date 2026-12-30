---
id: D-0819
title: This repository's close-out runs the Go tests of the changed packages and their importers without -short, since adding the importers' -short tests to the changed packages' full ones measured slower
kind: decision
sources: [S-1078, TH-1713, I-0505]
topics: [testing, verify, workflow, go]
paths: [system-flow.yaml, scripts/integration.sh, design/system/workflow.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [S-1085, T-4660, TH-1744]
---

# D-0819 This repository's close-out runs the Go tests of the changed packages and their importers without -short, since adding the importers' -short tests to the changed packages' full ones measured slower

TH-1713 asked which packages the close-out's scoped integration run, the `integration-changed` tier, takes. The planner and the orchestrator first recommended the changed packages alone without `-short`, with `go-test` on their importers with it. The story's agent then timed the whole Go suite on one core each way, 1155 s without `-short` and 780 s with it, and applied the package times to the 65 stories since 15 December 2026 that changed Go code in `flai/`:

| What the close-out runs | Median | Mean |
|---|---|---|
| Changed packages and importers without `-short`, as built | 16.8 min | 16.5 min |
| Changed packages without `-short`, then `go-test` on both with it | 19.5 min | 18.1 min |
| Changed packages alone, no importer's test | 7.6 min | 7.0 min |

The orchestrator withdrew its recommendation at 2026-12-29T20:03:48Z: "Keep criterion 2 as written." The scope as built is the one the operator chose on 2026-12-29, and it also finds a real-git test broken through an import before review.

So the close-out's Go tests are hardly shorter than the whole suite's: most stories change a package `flai/cmd` or `flai/internal/mcpserver` imports. What S-1078 saves is `smoke` in each close-out, and the whole suite's time in the validating lane, 5m34s on four cores. The one shorter choice is the third row, where an importer's broken test shows only in the lane, after review. The orchestrator left it to the operator to ask for, since it changes their decision. The times come from one run each on a busy host, good to a minute or two.

What the tiers run is in [ADR-0409](../adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md) and [workflow.md](../system/workflow.md#what-this-repository-runs-before-the-lane-and-in-it-s-1078).

Sources: S-1078 (`wip/archive/agents/S-1078.md`, Decisions), TH-1713, I-0505.
