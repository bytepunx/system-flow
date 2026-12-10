---
id: D-0558
title: The mcpserver tests' ownersServer sets Options.Slow to an hour, so a call slowed by host load logs no slow request event that a test reading the log would trip on (I-0329)
kind: cause
sources: [I-0329, S-0652, T-2843]
topics: [testing, flai, go, code]
paths: [flai/internal/mcpserver/server_test.go, design/issues/I-0329-teststartdevserversayswhatavitethatdoesnotanswer200answered-and.md]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0558 The mcpserver tests' ownersServer sets Options.Slow to an hour, so a call slowed by host load logs no slow request event that a test reading the log would trip on (I-0329)
