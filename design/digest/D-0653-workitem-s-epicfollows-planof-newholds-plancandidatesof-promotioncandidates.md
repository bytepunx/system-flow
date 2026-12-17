---
id: D-0653
title: workitem's EpicFollows, PlanOf, NewHolds, PlanCandidatesOf, PromotionCandidates, FinalizableLacks, Changes, and CancelledWith run the baseline workflow, and a caller outside workitem reads the repository's board only through their -In forms, which no caller outside workitem calls yet
kind: decision
sources: [S-0739, S-0843]
topics: [flai, go, code]
paths: [flai/internal/workitem, flai/internal/check/check_items.go, flai/internal/inbox, flai/internal/serve/replan.go, flai/internal/hostapi, flai/internal/mcpserver, flai/cmd, flai/internal/itemedit, flai/internal/messages, flai/internal/storygit, flai/internal/verify, flai/internal/metrics]
date: 2026-11-17
status: compacted
absorbed_by: ""
asked_again: []
cited: [TH-1269, TH-1270]
---

# D-0653 workitem's EpicFollows, PlanOf, NewHolds, PlanCandidatesOf, PromotionCandidates, FinalizableLacks, Changes, and CancelledWith run the baseline workflow, and a caller outside workitem reads the repository's board only through their -In forms, which no caller outside workitem calls yet
