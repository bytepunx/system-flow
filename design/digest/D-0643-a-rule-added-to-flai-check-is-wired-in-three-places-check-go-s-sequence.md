---
id: D-0643
title: A rule added to flai check is wired in three places, check.go's sequence, concurrent_test.go's oldOrder, and a file in everyRuleProject that makes it find something, and an item rule is called from the per-item pass as well
kind: decision
sources: [S-0741]
topics: [flai, go, code]
paths: [flai/internal/check/check.go, flai/internal/check/concurrent_test.go, flai/internal/check/check_items.go, flai/internal/check/check_workflow.go]
date: 2026-11-15
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0643 A rule added to flai check is wired in three places, check.go's sequence, concurrent_test.go's oldOrder, and a file in everyRuleProject that makes it find something, and an item rule is called from the per-item pass as well
