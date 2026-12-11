---
id: D-0584
title: "To run Go tests on one core, set GOMAXPROCS=1 in the environment, not go test -cpu 1, which bounds only the test binaries after init and leaves -parallel, the go command, the compiler, and the processes tests start unbounded"
kind: decision
sources: [S-0722]
topics: [go, testing, flai, code]
paths: [system-flow.yaml, scripts/integration.sh, scripts/test.sh, flai/internal/manifest/manifest_tests.go, flai/internal/mcpserver]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0584 To run Go tests on one core, set GOMAXPROCS=1 in the environment, not go test -cpu 1, which bounds only the test binaries after init and leaves -parallel, the go command, the compiler, and the processes tests start unbounded
