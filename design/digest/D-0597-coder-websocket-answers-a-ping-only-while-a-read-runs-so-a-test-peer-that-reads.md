---
id: D-0597
title: "coder/websocket answers a ping only while a read runs, so a test peer that reads its connection only on demand lets the client's ping time out under load and close it: channeltest.Dashboard now reads each connection for its whole life (I-0267)"
kind: cause
sources: [I-0267, S-0703, T-3044, T-3042]
topics: [testing, go, flai]
paths: [flai/internal/channel/channeltest/dashboard.go, flai/internal/serve/candidates_test.go, flai/internal/hostapi/components_test.go, flai/internal/serve/serve_test.go]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0597 coder/websocket answers a ping only while a read runs, so a test peer that reads its connection only on demand lets the client's ping time out under load and close it: channeltest.Dashboard now reads each connection for its whole life (I-0267)
