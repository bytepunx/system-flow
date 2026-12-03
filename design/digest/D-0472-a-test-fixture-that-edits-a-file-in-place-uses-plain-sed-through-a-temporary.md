---
id: D-0472
title: A test fixture that edits a file in place uses plain sed through a temporary file, never sed -i, since BSD sed on the flai workflow's macOS job reads the next word as a backup suffix
kind: decision
sources: [S-0572]
topics: [testing, ci, go, code]
paths: [flai/internal/mergequeue/preflight_test.go, ".github/workflows/flai.yml"]
date: 2026-11-03
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0472 A test fixture that edits a file in place uses plain sed through a temporary file, never sed -i, since BSD sed on the flai workflow's macOS job reads the next word as a backup suffix
