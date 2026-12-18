---
id: D-0426
title: "flai/internal/context cannot import flai/internal/verify, since verify imports context through check, so a pack that needs a story's last flai verify result reads .flai-cache/verify/<S-nnnn>.json itself"
kind: decision
sources: [S-0537, T-2309]
topics: [flai, go, code, cli, orchestration]
paths: [flai/internal/context/reasons_figures.go, flai/internal/context, flai/internal/verify, flai/internal/check]
date: 2026-10-29
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0807]
---

# D-0426 flai/internal/context cannot import flai/internal/verify, since verify imports context through check, so a pack that needs a story's last flai verify result reads .flai-cache/verify/<S-nnnn>.json itself
