---
id: D-0671
title: "A workitem Repo method that clones items itself, as ChildrenOf does, must give each clone the repository's workflow, else Item.Closed answers by the baseline; TestCloneSharesNothing exempts Item.flow, which the items of one call share read-only"
kind: decision
sources: [S-0842, I-0377]
topics: [flai, go, code, workflow]
paths: [flai/internal/workitem/item.go, flai/internal/workitem/repo.go, flai/internal/workitem/view.go, flai/internal/workitem/store_test.go]
date: 2026-11-18
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0807, S-0839, S-0843, TH-1309, TH-1310, TH-1311, TH-1312, TH-1313, TH-1314, TH-1316]
---

# D-0671 A workitem Repo method that clones items itself, as ChildrenOf does, must give each clone the repository's workflow, else Item.Closed answers by the baseline; TestCloneSharesNothing exempts Item.flow, which the items of one call share read-only
