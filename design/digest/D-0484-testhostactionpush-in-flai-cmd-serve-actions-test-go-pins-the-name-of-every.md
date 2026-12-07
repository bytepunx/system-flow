---
id: D-0484
title: TestHostActionPush in flai/cmd/serve_actions_test.go pins the name of every host action, so a story that adds one to hostapi.Actions changes that test too
kind: decision
sources: [S-0577, T-2473]
topics: [host-actions, flai, go, code]
paths: [flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes.go]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0484 TestHostActionPush in flai/cmd/serve_actions_test.go pins the name of every host action, so a story that adds one to hostapi.Actions changes that test too
