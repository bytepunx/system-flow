---
id: D-0530
title: "flai accept's preflight markdown lint takes the preview's DirtyFiles, which keep git's quoting of a file name with a tab, newline, or double quote, so such a file gets no lint at preflight: accepted as an edge"
kind: decision
sources: [S-0609, T-2658]
topics: [flai, cli, markdown]
paths: [flai/cmd/accept_markdown.go, flai/internal/preview/accept.go, flai/cmd/accept.go]
date: 2026-11-08
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0530 flai accept's preflight markdown lint takes the preview's DirtyFiles, which keep git's quoting of a file name with a tab, newline, or double quote, so such a file gets no lint at preflight: accepted as an edge
