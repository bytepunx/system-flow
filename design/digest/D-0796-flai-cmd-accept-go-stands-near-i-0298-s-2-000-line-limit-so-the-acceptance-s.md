---
id: D-0796
title: flai/cmd/accept.go stands near I-0298's 2,000-line limit, so the acceptance's stop answers live in flai/cmd/accept_stop.go and new acceptance code goes in a file of its own
kind: decision
sources: [S-1029, I-0298]
topics: [flai, cli, go, acceptance, code]
paths: [flai/cmd/accept.go, flai/cmd/accept_stop.go]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0796 flai/cmd/accept.go stands near I-0298's 2,000-line limit, so the acceptance's stop answers live in flai/cmd/accept_stop.go and new acceptance code goes in a file of its own

S-1029 added `flai accept --lane`'s return to review, which took `flai/cmd/accept.go` past 2,000 lines, the size [I-0298](../issues/I-0298-five-source-files-under-flai-are-over-2-000-lines.md) holds a Go source file under. Its narrative records the decision:

```text
cmd/accept.go passed 2000 lines with the --lane return; the acceptance's stop
answers (sendBackUnsettled, sendBackStop, returnLaneStop, storyAgentCanRun)
moved to cmd/accept_stop.go (I-0298's limit).
```

After the move `accept.go` has 1,931 lines and `accept_stop.go` 194. A story that changes how an acceptance stops, sends a story back, or returns it from the lane edits `accept_stop.go`; one that adds to `flai accept` puts the new code in a file of its own beside `accept.go` rather than growing it past the limit again.

Sources: the Decisions of `wip/archive/agents/S-1029.md`, and I-0298.
