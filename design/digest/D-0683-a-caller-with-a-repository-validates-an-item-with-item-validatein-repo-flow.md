---
id: D-0683
title: "A caller with a repository validates an item with Item.ValidateIn(repo.Flow()), which accepts the project's workflow states and the baseline's names; Item.Validate alone judges by the baseline"
kind: cause
sources: [I-0422, S-0815, I-0504, S-1016, S-1108]
topics: [flai, go, code, workflow, verify, testing]
paths: [flai/internal/workitem/item.go, flai/internal/workitem/repo.go, flai/internal/check/check_items.go, flai/internal/itemedit/itemedit.go, flai/internal/itemedit/forecasts.go, flai/internal/workitem/create.go, flai/internal/workitem/workitem_test.go]
date: 2026-11-29
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0683 A caller with a repository validates an item with Item.ValidateIn(repo.Flow()), which accepts the project's workflow states and the baseline's names; Item.Validate alone judges by the baseline
