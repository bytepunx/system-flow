---
id: D-0416
title: flai test's go-test tier can hit go test's 10-minute timeout on flai/internal/mcpserver under -race on a loaded host with no test hung, naming only the package (I-0227)
kind: cause
sources: [S-0535, I-0227, S-0417, S-0548, S-0540, S-0722]
topics: [flai, go, mcp, code]
paths: [flai/internal/mcpserver, system-flow.yaml, flai/internal/verify/select.go, flai/internal/verify/gotest.go, design/system/project-manifest.md, scripts/integration.sh]
date: 2026-10-29
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0540, T-2327, T-2328]
---

# D-0416 flai test's go-test tier can hit go test's 10-minute timeout on flai/internal/mcpserver under -race on a loaded host with no test hung, naming only the package (I-0227)
