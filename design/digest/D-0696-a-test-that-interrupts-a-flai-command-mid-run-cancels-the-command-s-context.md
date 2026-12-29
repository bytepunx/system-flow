---
id: D-0696
title: A test that interrupts a flai command mid-run cancels the command's context through cobra's ExecuteContext once its tier has written a marker file, never SIGTERM to the test process, and the tier execs its long command so the cancel kills what holds the output pipe
kind: decision
sources: [S-0861, I-0430]
topics: [testing, verify, close-out, go]
paths: [flai/cmd/verify_test.go]
date: 2026-11-29
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0696 A test that interrupts a flai command mid-run cancels the command's context through cobra's ExecuteContext once its tier has written a marker file, never SIGTERM to the test process, and the tier execs its long command so the cancel kills what holds the output pipe
