---
id: D-0538
title: flai guard's HostAPIReads leaves out the host API methods that mark, pull, or start something or were not checked, so a task sub-agent is refused them until a story checks one's code and moves it to the list
kind: decision
sources: [S-0612, I-0307]
topics: [flai, cli, go, code]
paths: [flai/internal/guard/guard.go, flai/internal/hostapi/guardreads_test.go, design/system/flai-cli.md]
date: 2026-11-09
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0946, S-0983, S-1019, T-4185, T-4328]
---

# D-0538 flai guard's HostAPIReads leaves out the host API methods that mark, pull, or start something or were not checked, so a task sub-agent is refused them until a story checks one's code and moves it to the list
