---
id: D-0470
title: Tasks that change flai/internal/guard, flai/internal/check, and flai/cmd cannot share a layer, since check imports guard and cmd imports both, so each task's flai test builds what the others change
kind: decision
sources: [S-0553, S-0571, S-0602, S-0601, S-0654, S-0674, S-0678, S-0662, S-0746, S-0743, S-0741, S-0799, S-0742, S-0807, S-0844, S-0902]
topics: [planning, go, code, flai]
paths: [flai/internal/guard, flai/internal/check, flai/cmd, flai/internal/serve, flai/internal/roles, flai/internal/workitem, flai/internal/messages, flai/internal/threads, flai/internal/components, flai/internal/itemedit, flai/internal/storygit, flai/internal/taskdone, flai/internal/preview, flai/internal/mcpserver, flai/internal/mergequeue, flai/internal/verify, flai/internal/atomicfile, flai/internal/docedit]
date: 2026-11-03
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0601, S-0744, S-1004, S-1005, T-4257, TH-1208, TH-1209, TH-1210, TH-1211, TH-1212, TH-1214, TH-1216, TH-1218, TH-1219]
---

# D-0470 Tasks that change flai/internal/guard, flai/internal/check, and flai/cmd cannot share a layer, since check imports guard and cmd imports both, so each task's flai test builds what the others change
