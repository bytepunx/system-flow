---
id: D-0421
title: A refusal of a hand start in flai serve sits in the exported start function, not its Check function, since the replanner and the schedules call the Check functions too and a refusal there would drop their item
kind: decision
sources: [S-0534, S-0418]
topics: [orchestration, go]
paths: [flai/internal/serve, flai/internal/serve/budget.go]
date: 2026-10-29
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0418, T-1748]
---

# D-0421 A refusal of a hand start in flai serve sits in the exported start function, not its Check function, since the replanner and the schedules call the Check functions too and a refusal there would drop their item
