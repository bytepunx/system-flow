---
id: D-0664
title: A send back by hand opens its thread by flai with storygit.SentBackPrefix, so flai serve's startAcceptSentBack and resolveAcceptSentBack start and resolve it as an acceptance's send back, and tell the two apart by the title's by-hand suffix with sendback.ByHandMover
kind: decision
sources: [S-0823, I-0397, S-0810]
topics: [flai, cli, go, code]
paths: [flai/internal/sendback/sendback.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_start.go, flai/internal/serve/statejob.go, flai/internal/harness/harness.go]
date: 2026-11-17
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0810]
---

# D-0664 A send back by hand opens its thread by flai with storygit.SentBackPrefix, so flai serve's startAcceptSentBack and resolveAcceptSentBack start and resolve it as an acceptance's send back, and tell the two apart by the title's by-hand suffix with sendback.ByHandMover
