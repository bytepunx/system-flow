---
id: D-0482
title: flai/internal/kluster streams a command's output through an Exec interface of its own, because execx.Runner returns a command's combined output only when it ends
kind: decision
sources: [S-0577, T-2474, S-0578]
topics: [kluster, flai, go, code, testing]
paths: [flai/internal/kluster/kluster.go, flai/internal/kluster/deploy.go, flai/internal/execx/execx.go]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0482 flai/internal/kluster streams a command's output through an Exec interface of its own, because execx.Runner returns a command's combined output only when it ends
