---
id: D-0594
title: "pilot reads its start request strictly, refusing unknown fields, so a new field on harness.Request breaks every container start on an agent image built before it; key container-only behaviour on Request.Inner instead"
kind: decision
sources: [S-0689, T-3027]
topics: [harness, docker, go, code]
paths: [flai/internal/pilot/request.go, flai/internal/harness/harness.go]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0594 pilot reads its start request strictly, refusing unknown fields, so a new field on harness.Request breaks every container start on an agent image built before it; key container-only behaviour on Request.Inner instead
