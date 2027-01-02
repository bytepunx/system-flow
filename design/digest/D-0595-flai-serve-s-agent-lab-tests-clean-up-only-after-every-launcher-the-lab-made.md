---
id: D-0595
title: flai serve's agent-lab tests clean up only after every launcher the lab made has stopped waiting for a PID, since a restart's second launcher records its run under the temp folder after the stub exits
kind: cause
sources: [I-0343, S-0715, T-3112, S-1240]
topics: [testing, go, flai, code]
paths: [flai/internal/serve/agents_test.go, flai/internal/serve/agents_start.go]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0595 flai serve's agent-lab tests clean up only after every launcher the lab made has stopped waiting for a PID, since a restart's second launcher records its run under the temp folder after the stub exits
