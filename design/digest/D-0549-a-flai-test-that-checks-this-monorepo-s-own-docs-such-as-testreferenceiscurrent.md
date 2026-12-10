---
id: D-0549
title: A flai test that checks this monorepo's own docs, such as TestReferenceIsCurrent, runs under -short and fails, not skips, when the docs are absent, since the flai module's tests run only in this monorepo
kind: decision
sources: [S-0634, I-0308, I-0327, S-0827]
topics: [testing, go]
paths: [flai/cmd/reference_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/verify/select_test.go]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0549 A flai test that checks this monorepo's own docs, such as TestReferenceIsCurrent, runs under -short and fails, not skips, when the docs are absent, since the flai module's tests run only in this monorepo
