---
id: D-0762
title: "go-test-json takes a t.Log line written as file.go:N: in a failing test's output as a finding of its own, since go test -json does not tell a log line from an error line; --max bounds the noise"
kind: decision
sources: [S-0989, I-0497]
topics: [testing, flai, go]
paths: [flai/internal/verify/gotest.go, design/system/project-manifest.md]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0762 go-test-json takes a t.Log line written as file.go:N: in a failing test's output as a finding of its own, since go test -json does not tell a log line from an error line; --max bounds the noise

S-0989 made `go-test-json` give each failure a failing Go test prints, its `file.go:line:` and the lines indented under it, as a finding of its own, so every wrong row of a table test shows in one run ([I-0497](../issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md)). `design/system/project-manifest.md` states that.

What it leaves out, from S-0989's narrative decisions: "A t.Log line written as file.go:N: in a failing test's output becomes a finding too, as it already was when it came first: go test -json does not tell a log line from an error line. --max bounds the noise." A failing test that logs with `t.Log` therefore shows more findings than it has failures, and this is by design, not a defect to remediate.

The story also chose a finding per failure over one finding with a count, since "a count would still leave one row fixed per run."
