---
id: D-0732
title: Two tasks that change flaiover run one after the other, not in one layer at once, since its vitest and svelte-check tiers run over the whole project and a sibling's half-done edit fails the other's tests
kind: decision
sources: [S-0921]
topics: [planning, flaiover, sveltekit, code]
paths: [flaiover/src]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: [S-0947]
---

# D-0732 Two tasks that change flaiover run one after the other, not in one layer at once, since its vitest and svelte-check tiers run over the whole project and a sibling's half-done edit fails the other's tests

S-0921's planner put T-3908, the board card's deploy and checks dots, and T-3909, the Deployments page, in one layer. The story's agent ran them one after the other.

From S-0921's narrative (`wip/archive/agents/S-0921.md`, Decisions):

```text
Ran T-3908 and T-3909 one after the other, not at once: both change flaiover,
whose vitest and svelte-check tiers run over the whole project, so a sibling's
half-done edit would fail the other's tests; and T-3909 reuses the deploying
and checking dots T-3908 adds.
```

So a planner or a story's agent gives a task that changes `flaiover` an `after` on any other task of the story that changes it, even when they share no file, or runs each in its own task worktree and tests them together before either closes. This is the flaiover form of D-0690, which says the same of two tasks in one Go package.

Source: S-0921.
