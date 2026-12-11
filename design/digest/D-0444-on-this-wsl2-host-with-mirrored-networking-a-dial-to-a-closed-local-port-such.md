---
id: D-0444
title: "On this WSL2 host with mirrored networking a dial to a closed local port such as 127.0.0.1:1 hangs to the connect timeout, so a test that needs an unreachable URL dials a listener it opened on 127.0.0.1:0 and closed"
kind: cause
sources: [S-0548, T-2365, T-2362, S-0645, T-2816, I-0321]
topics: [testing, go, code]
paths: [flai/cmd/dashboard_test.go, flai/internal/selfupgrade/selfupgrade.go, flai/internal/serve/mcp_test.go, flai/cmd/dashboard_porthold.go, flai/cmd/dashboard_porthold_test.go]
date: 2026-10-31
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0645, S-0941, T-2816, T-4030, TH-0958, TH-1457]
---

# D-0444 On this WSL2 host with mirrored networking a dial to a closed local port such as 127.0.0.1:1 hangs to the connect timeout, so a test that needs an unreachable URL dials a listener it opened on 127.0.0.1:0 and closed
