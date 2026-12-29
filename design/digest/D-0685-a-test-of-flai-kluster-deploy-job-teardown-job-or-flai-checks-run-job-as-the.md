---
id: D-0685
title: A test of flai kluster deploy --job, teardown --job, or flai checks run --job as the host runs them makes the main checkout's .flai-cache/kluster first, since a checkout without it asks through the story's agent cache folder
kind: decision
sources: [S-0849, T-3658]
topics: [kluster, go, code, testing]
paths: [flai/cmd/kluster_test.go, flai/internal/kluster/request.go]
date: 2026-11-29
status: compacted
absorbed_by: ""
asked_again: []
cited: [TH-1339]
---

# D-0685 A test of flai kluster deploy --job, teardown --job, or flai checks run --job as the host runs them makes the main checkout's .flai-cache/kluster first, since a checkout without it asks through the story's agent cache folder
