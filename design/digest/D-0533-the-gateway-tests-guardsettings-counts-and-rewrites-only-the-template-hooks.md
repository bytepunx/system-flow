---
id: D-0533
title: "The gateway tests' guardSettings counts and rewrites only the template hooks' runs of flai guard, after $( or a semicolon and a space, never the hooks' message 'flai guard did not run', so a hook change keeps that shape"
kind: decision
sources: [S-0591, I-0303]
topics: [testing, flai, go, code, harness]
paths: [flai/internal/serve/gateway_test.go, template/root/.claude/settings.json]
date: 2026-11-09
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0533 The gateway tests' guardSettings counts and rewrites only the template hooks' runs of flai guard, after $( or a semicolon and a space, never the hooks' message 'flai guard did not run', so a hook change keeps that shape
