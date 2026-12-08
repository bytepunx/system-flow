---
id: D-0529
title: "A task that adds or changes real-git tests, which skip under flai test's -short, runs them with scripts/integration.sh -run '<tests>' before it closes"
kind: decision
sources: [S-0609, S-0702, S-0817, S-0860, S-0863]
topics: [testing, go, flai]
paths: [scripts/integration.sh, system-flow.yaml, design/conventions/code-quality.md, flai/internal/mergequeue/batch_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/stream_sync_test.go, flai/internal/storygit/sync_test.go, flai/internal/issues/merge_test.go, flai/internal/taskdone/taskdone_test.go]
date: 2026-11-08
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0529 A task that adds or changes real-git tests, which skip under flai test's -short, runs them with scripts/integration.sh -run '<tests>' before it closes
