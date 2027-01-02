---
id: D-0732
title: Two tasks that change flaiover run one after the other, not in one layer at once, since its vitest and svelte-check tiers run over the whole project and a sibling's half-done edit fails the other's tests
kind: decision
sources: [S-0921, S-0947, S-0949, S-0956, S-0955, S-1020, S-1022, S-1036, S-1037, S-1066, S-1048, S-1049, S-1051, S-1050, S-1082, S-1083, S-1052, S-1053, S-1084, S-1054, TH-1736, S-1141]
topics: [planning, flaiover, sveltekit, code]
paths: [flaiover/src]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: [S-0947, S-0949, S-0950, S-0955, S-0956, S-1020, S-1022, S-1036, S-1037, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1066, S-1071, S-1072, S-1082, S-1083, S-1084, T-4017, T-4045, T-4414, T-4415, T-4458, T-4461, T-4464, T-4466, T-4469, T-4470, T-4473, T-4474, T-4476, T-4478, T-4641, T-4642, T-4644, T-4731, TH-1584, TH-1596, TH-1597, TH-1601, TH-1729, TH-1730, TH-1732, TH-1733, TH-1734, TH-1735, TH-1736, TH-1739, TH-1741, TH-1742, TH-1751, TH-1752, TH-1753]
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

S-0947's agent re-planned its planner's layers into a chain on this entry. A task that changes only documentation selects neither tier, so it may share a layer with a flaiover task. From S-0947's narrative (`wip/archive/agents/S-0947.md`, Decisions):

```text
Re-planned the planner's layers into a chain, citing D-0732: T-4004 → T-4005 →
T-4006 → {T-4007, T-4009} → T-4008. Two tasks that change flaiover can't share
a layer, because vitest and svelte-check run over the whole project. T-4009 is
docs only, so it runs beside T-4007.
```

S-0949's agent kept its planner's chain on this entry. A docs task that describes the page a flaiover task builds still waits for that task, because it describes what the task built, not because a test tier runs. From S-0949's narrative (`wip/archive/agents/S-0949.md`, Decisions):

```text
Kept the planner's three tasks and their chain T-4013 → T-4014 → T-4015, one
per layer: T-4014 renders T-4013's model, and both change flaiover, whose
vitest and svelte-check tiers run over the whole project, so they cannot share
a layer (D-0732). T-4015 describes the page T-4014 builds, so it waits for it
rather than running beside it.
```

S-0956's agent chained its flaiover tasks on this entry and let a task that changes only Go under `flai/` share the first layer with one of them, since the Go tiers and the flaiover tiers select different paths. From S-0956's narrative (`wip/archive/agents/S-0956.md`, Decisions):

```text
Layers: [T-4062, T-4044] → [T-4045] → [T-4046] → [T-4047]. The flaiover tasks
run one after another, since vitest and svelte-check run over the whole project
(D-0732); T-4062 is Go only, so it shares layer 1.
```

S-0955's agent kept its planner's chain on this entry for two flaiover tasks that share no file, one building a model and one building components, which a third task then puts together. From S-0955's narrative (`wip/archive/agents/S-0955.md`, Decisions):

```text
Kept the planner's four tasks and their words, and chained them T-4040 → T-4041
→ T-4042 → T-4043, one per layer, citing D-0732: T-4040 and T-4041 share no
file, but both change flaiover, whose vitest and svelte-check tiers run over the
whole project, so a sibling's half-done edit would fail the other's tests.
```

S-1020's agent re-planned its planner's layers into a chain on this entry: two flaiover tasks that share no file, a rail and a file view, then the page that composes them, then the docs task that describes that page. From S-1020's narrative (`wip/archive/agents/S-1020.md`, Decisions):

```text
Re-planned the layers into a chain, citing D-0732: T-4330 → T-4331 → T-4332 →
T-4333 → T-4334, one per layer. T-4331 and T-4332 share no file, but both
change flaiover, whose vitest and svelte-check tiers run over the whole
project. T-4333 composes the two components and T-4334 describes the page
T-4333 builds.
```

S-1022's agent kept its planner's chain on this entry: three flaiover tasks, each using the one before it (the types, then the component, then its placement on the page), then the docs task that describes the blocks the third builds. From S-1022's narrative (`wip/archive/agents/S-1022.md`, Decisions):

```text
Kept the planner's four tasks and their words, chained T-4340 → T-4341 →
T-4342 → T-4343, one per layer, citing D-0732: T-4340, T-4341, and T-4342 all
change flaiover, whose vitest and svelte-check tiers run over the whole
project, and each uses the one before it (types, then the component, then its
placement). T-4343 describes the blocks as T-4342 builds them, so it waits for
it.
```

S-1037's and S-1036's agents re-planned their planners' layers into chains on this entry, one task per layer: T-4413 → T-4497 → T-4414 → T-4415 → T-4416, and T-4408 → T-4409 → T-4410 → T-4411 → T-4412. In each, the tasks draw a component the first one builds, and the last describes the pages the others change (`wip/archive/agents/S-1037.md` and `S-1036.md`, Decisions).

S-1066's agent kept its planner's chain on this entry: T-4538 → T-4539 → T-4540, one per layer. The first two both change `Review.svelte` and `review.ts`, and the last describes what the two build (`wip/archive/agents/S-1066.md`, Decisions).

S-1048's agent kept its planner's chain on this entry: T-4456 → T-4457 → T-4458 → T-4459, one per layer. A sweep of `flaiover/src` that only reads selects no tier, so an explorer ran it beside T-4456 (`wip/archive/agents/S-1048.md`, Decisions).

S-1049's and S-1051's agents kept one task per layer on this entry: T-4695 → T-4460 → T-4461 → T-4462, and T-4465 → T-4466 → T-4468. In S-1051 the first two share no file. In each the last task describes what the others build (`wip/archive/agents/S-1049.md` and `S-1051.md`, Decisions).

S-1050's agent kept its planner's chain on this entry: T-4463 → T-4464, one per layer. Both also change `item.svelte.test.ts` (`wip/archive/agents/S-1050.md`, Decisions).

S-1082's agent kept its planner's chain on this entry: T-4637 → T-4638 → T-4639, one per layer. Each edits `Review.svelte` and its test (`wip/archive/agents/S-1082.md`, Decisions).

S-1083's agent kept its planner's chain on this entry: T-4640 → T-4641 → T-4642, one per layer. The last also uses a rule on cut IDs the second makes (`wip/archive/agents/S-1083.md`, Decisions).

S-1052's agent kept its planner's layers on this entry: T-4467 → {T-4469, T-4471} → T-4470. T-4469 shares no path with T-4467 and still waits for it. T-4471 changes only documents, so it ran beside T-4469, as S-0947's did (`wip/archive/agents/S-1052.md`, Decisions).

S-1053's agent kept its planner's layers on this entry: T-4472 → {T-4473, T-4477} → T-4474. T-4477 changes only documents, so it shares a layer with T-4473, as in S-1052 (`wip/archive/agents/S-1053.md`, Decisions).

S-1084's agent kept its planner's chain on this entry: T-4643 → T-4644, one per layer. The second also uses the new-tab prop the first adds to `LogText` (`wip/archive/agents/S-1084.md`, Decisions).

S-1054's agent kept its planner's chain on this entry: T-4475 → T-4476 → T-4478, one per layer. The three share no file (`wip/archive/agents/S-1054.md`, Decisions; the plan is on TH-1736).

S-1141's agent departed from this entry once, without trouble. It kept its planner's layers and ran T-4933 and T-4934, two cards that are each a new component with its own test and examples, in one layer and one worktree, since they "share no path" (`wip/archive/agents/S-1141.md`, Decisions). It told each sub-agent that a sibling was writing in the same worktree, and that a svelte-check or lint failure in the sibling's files was not to be fixed but run again after a minute. The two closed 20 s apart. So two tasks that only add files, and that nothing else imports yet, can share a layer with that brief. Its other flaiover tasks ran one after the other, and T-4938, which changed mostly documents, ran beside T-4936 although the plan had it wait. The sub-agent checked its text against T-4936's files at the end.

Sources: S-0921, S-0947, S-0949, S-0956, S-0955, S-1020, S-1022, S-1036, S-1037, S-1066, S-1048, S-1049, S-1051, S-1050, S-1082, S-1083, S-1052, S-1053, S-1084, S-1054, TH-1736, S-1141.
