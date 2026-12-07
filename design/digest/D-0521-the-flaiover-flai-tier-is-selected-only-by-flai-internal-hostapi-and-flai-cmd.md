---
id: D-0521
title: The flaiover-flai tier is selected only by flai/internal/hostapi and flai/cmd/hostapi.go, not by every Go change, since it builds flai and runs the 12 flaiover test files that drive it
kind: decision
sources: [S-0592, I-0304, S-0756]
topics: [flai, flaiover, testing]
paths: [system-flow.yaml, flai/internal/verify/select_test.go, flaiover/src/lib/server/testing.ts, flaiover/src/lib/server/workflow.test.ts]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0521 The flaiover-flai tier is selected only by flai/internal/hostapi and flai/cmd/hostapi.go, not by every Go change, since it builds flai and runs the 12 flaiover test files that drive it
