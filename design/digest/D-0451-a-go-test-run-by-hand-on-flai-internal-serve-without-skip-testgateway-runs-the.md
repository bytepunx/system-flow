---
id: D-0451
title: "A go test run by hand on flai/internal/serve without -skip '^TestGateway' runs the paid gateway checks, which flai test's go-test tier always skips"
kind: decision
sources: [S-0549, S-0685, I-0334, S-0708, S-0928]
topics: [testing, go, flai]
paths: [flai/internal/serve/gateway_test.go, system-flow.yaml, design/conventions/delegation.md, design/conventions/code-quality.md, design/issues/I-0334-testgatewaystreamisjudged-and-testgatewaymissingnameswhatismissing-run-in-no.md]
date: 2026-11-02
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0708, S-0795, TH-1015]
---

# D-0451 A go test run by hand on flai/internal/serve without -skip '^TestGateway' runs the paid gateway checks, which flai test's go-test tier always skips
