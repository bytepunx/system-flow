---
id: D-0427
title: flai serve's Run returned before a served project's loop goroutine and its watcher's looks ended, so a look in flight wrote into a test's temp folder after the test and its cleanup failed with directory not empty
kind: cause
sources: [S-0418, T-2343, I-0233, S-0548, S-0543, T-2435]
topics: [go, flai, code]
paths: [flai/internal/serve/serve.go, flai/internal/serve/serve_test.go]
date: 2026-10-29
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0543, S-0690, T-2984, TH-0813]
---

# D-0427 flai serve's Run returned before a served project's loop goroutine and its watcher's looks ended, so a look in flight wrote into a test's temp folder after the test and its cleanup failed with directory not empty
