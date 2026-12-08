---
id: D-0402
title: A test fixture project that flai writes items in needs a .gitignore listing .flai-cache/, since the items lock lives there and the write check refuses a project without it
kind: cause
sources: [S-0479, S-0484, I-0191, S-0531, I-0221, S-0525, S-0600, S-0598]
topics: [testing, code, flai, flaiover, performance, cli]
paths: [flaiover/src/lib/server/writes.test.ts, flai/cmd, flai/internal/storygit/committed.go, design/system/server-performance.md, flai/internal/itemnew/itemnew.go, flai/internal/check/scope.go, flai/internal/workitem/kept.go, flai/internal/mdlint/kept.go, flai/internal/check/itemwrite.go, design/adrs/0264-a-checked-write-of-a-work-item-runs-only-the-rules-the-write-can-affect-before.md]
date: 2026-10-28
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0600, TH-0696]
---

# D-0402 A test fixture project that flai writes items in needs a .gitignore listing .flai-cache/, since the items lock lives there and the write check refuses a project without it
