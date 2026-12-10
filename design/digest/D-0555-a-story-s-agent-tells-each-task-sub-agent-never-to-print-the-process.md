---
id: D-0555
title: A story's agent tells each task sub-agent never to print the process environment, since under flai serve it holds the host's API keys and a scratch test that printed it put them in the session's tool output
kind: decision
sources: [S-0628, T-2777]
topics: [delegation, testing, code]
paths: [design/conventions/safety.md, design/conventions/delegation.md]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0555 A story's agent tells each task sub-agent never to print the process environment, since under flai serve it holds the host's API keys and a scratch test that printed it put them in the session's tool output
