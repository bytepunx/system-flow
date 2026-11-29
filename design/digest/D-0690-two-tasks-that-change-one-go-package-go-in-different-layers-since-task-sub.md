---
id: D-0690
title: Two tasks that change one Go package go in different layers, since task sub-agents editing one package at once break each other's builds and collide on test helper names
kind: decision
sources: [S-0852, S-0746, S-0741, S-0859]
topics: [planning, go, code]
paths: [flai/internal/mcpserver, flai/internal/check, flai/internal/storygit]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0690 Two tasks that change one Go package go in different layers, since task sub-agents editing one package at once break each other's builds and collide on test helper names

Three stories' agents, reviewing the planner's tasks, moved a task that the planner had put in the same layer as another into the next layer, because both changed one Go package.

From S-0852's narrative (`wip/archive/agents/S-0852.md`, Decisions):

```text
T-3622 now waits for T-3621 because both change flai/internal/mcpserver, and
parallel tasks in one Go package collide on test helpers.
```

From S-0746's narrative (`wip/archive/agents/S-0746.md`, Decisions):

```text
T-3225 waits for T-3224 (after), because both change flai/internal/mcpserver:
sub-agents editing one package in the same worktree at once break each
other's builds and collide on test helper names.
```

From S-0741's narrative (`wip/archive/agents/S-0741.md`, Decisions), on `flai/internal/check`: "both change and test package flai/internal/check, so a half-done edit in one breaks the other's build".

So a planner or a story's agent gives a task that changes a Go package an `after` on every other task of the story that changes the same package, even when the two share no file. Tasks in different packages that do not import each other may still run together. For packages that import each other, see D-0470.

S-0859 kept two such tasks in one layer and ran one apart instead, from its narrative (`wip/archive/agents/S-0859.md`, Decisions): "T-3667 ran in its own worktree (task/T-3667) because it shares the storygit package with T-3666. Its two files were copied back and the worktree removed." A task worktree keeps the builds apart, but the two can still collide on test helper names when the files come back, so check for duplicate helpers and run `flai test` after the copy. A task worktree is made by hand from `story/S-nnnn` (D-0396).

Sources: S-0852, S-0746, S-0741, S-0859.
