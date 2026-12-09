---
id: D-0536
title: publish.preview and the publish that tags keep reading git through PendingBatch, not the main-refs watcher's kept history, since the operator reads the preview right before a publish
kind: decision
sources: [S-0604]
topics: [server-side, back-end, flai, go]
paths: [flai/internal/release/history.go, flai/internal/release/release.go, flai/internal/serve/mergequeue.go, design/system/server-performance.md]
date: 2026-11-09
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0536 publish.preview and the publish that tags keep reading git through PendingBatch, not the main-refs watcher's kept history, since the operator reads the preview right before a publish
