---
id: D-0770
title: A function whose signature a story changes is changed in place with all its callers in one task, not given a second form beside the old one for a later task to remove, so each task's close stays green and no old form is left behind
kind: decision
sources: [S-0995]
topics: [planning, go, code]
paths: [flai/internal/agentimage/agentimage.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0770 A function whose signature a story changes is changed in place with all its callers in one task, not given a second form beside the old one for a later task to remove, so each task's close stays green and no old form is left behind

S-0995's planner drafted T-4194 to add a resolver form of `agentimage.Needed` beside the old one, and T-4195 to move the callers onto it and remove the old form. The story's agent cancelled T-4195 and folded its callers into T-4194.

From S-0995's narrative (`wip/archive/agents/S-0995.md`, Decisions):

```text
Cancelled T-4195 and folded its callers into T-4194: changing
agentimage.Needed in place with its callers in one task keeps each close
green and leaves no second form of Needed behind, where the planner had
added a resolver form beside the old one for a later task to remove.
```

So a planner or a story's agent puts a signature change and the callers it breaks in one task. A second task that only removes an old form is not drafted.
