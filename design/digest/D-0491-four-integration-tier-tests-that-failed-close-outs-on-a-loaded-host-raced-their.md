---
id: D-0491
title: Four integration-tier tests that failed close-outs on a loaded host raced their own setup, so each now waits for the event it depends on rather than sleeping longer (I-0247)
kind: cause
sources: [I-0247, S-0569, T-2522, T-2525, T-2528, T-2529, I-0252, S-0617, T-2723, T-2724, S-0690, T-2981, T-2984]
topics: [testing, flai, go, code]
paths: [flai/internal/serve/outdated_test.go, flai/internal/serve/serve_test.go, flai/internal/mcpserver/folder_test.go, flai/cmd/host_integration_test.go, flai/internal/release/outdated.go, flai/internal/release/outdated_test.go, design/issues/I-0271-flai-host-restarts-a-project-s-mcp-server-on-the-same-port-while-another.md, design/issues/I-0273-flai-serve-takes-a-project-s-watcher-s-first-snapshot-after-its-first-looks-so.md, design/issues/I-0252-testservesaystheflaiisolderthantheproject-fails-under-load-project-info-is.md, flai/internal/watch/watch.go, flai/internal/serve/serve.go]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0543, S-0690]
---

# D-0491 Four integration-tier tests that failed close-outs on a loaded host raced their own setup, so each now waits for the event it depends on rather than sleeping longer (I-0247)
