---
id: D-0676
title: "Since S-0843 every caller outside workitem that has a repository calls the workitem -In forms with repo.Flow(); a NewHolds(nil, ...) claim of bare touches reads no task and keeps the baseline form, and serve's direct baselineFlow reads are I-0406"
kind: decision
sources: [S-0843, I-0379, I-0406, S-0851, I-0402]
topics: [flai, go, code, workflow]
paths: [flai/internal/workitem/hold.go, flai/internal/messages/share.go, flai/internal/check/check_items.go, flai/internal/storygit/sync.go, flai/internal/mcpserver/shared.go, flai/internal/verify/story.go, flai/internal/serve/replan.go, flai/internal/serve/flow.go, flai/internal/serve/kluster.go, flai/internal/serve/components.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/orchestrate_reasons.go]
date: 2026-11-27
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0851, TH-1333]
---

# D-0676 Since S-0843 every caller outside workitem that has a repository calls the workitem -In forms with repo.Flow(); a NewHolds(nil, ...) claim of bare touches reads no task and keeps the baseline form, and serve's direct baselineFlow reads are I-0406
