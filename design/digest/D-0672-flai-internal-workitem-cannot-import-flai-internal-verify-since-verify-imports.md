---
id: D-0672
title: flai/internal/workitem cannot import flai/internal/verify, since verify imports workitem, so Repo.Move reads a story's verify record through the leaf package flai/internal/verifyrecord, which both read
kind: decision
sources: [S-0807, T-3454, T-3457, S-0808]
topics: [verify, workflow, go, code, flai]
paths: [flai/internal/verifyrecord, flai/internal/workitem/rules.go, flai/internal/verify, flai/internal/mergequeue/eligible.go]
date: 2026-11-18
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0808, S-0809, TH-1314, TH-1316]
---

# D-0672 flai/internal/workitem cannot import flai/internal/verify, since verify imports workitem, so Repo.Move reads a story's verify record through the leaf package flai/internal/verifyrecord, which both read
