---
id: D-0693
title: When flai upgrade adds a workflow file it migrated from the manifest's queue keys, the lock records the template's hash for it, not the written file's, so the next upgrade does not report the project's board.md as a changed baseline
kind: decision
sources: [S-0813, T-3461]
topics: [template, workflow, flai, go, code]
paths: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/workflows/board.md]
date: 2026-11-29
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0693 When flai upgrade adds a workflow file it migrated from the manifest's queue keys, the lock records the template's hash for it, not the written file's, so the next upgrade does not report the project's board.md as a changed baseline
