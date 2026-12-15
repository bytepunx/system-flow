---
id: D-0636
title: flai task done's text report prints the sync through printSyncChecks, which reads each branch's state on the baseline workflow, while flai stream sync calls printSyncChecksOn with the repository's workflow
kind: decision
sources: [S-0744, S-0755]
topics: [cli, go, flai, git]
paths: [flai/cmd/stream_sync.go, flai/cmd/task_done.go, flai/cmd/stream.go]
date: 2026-11-15
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0636 flai task done's text report prints the sync through printSyncChecks, which reads each branch's state on the baseline workflow, while flai stream sync calls printSyncChecksOn with the repository's workflow
