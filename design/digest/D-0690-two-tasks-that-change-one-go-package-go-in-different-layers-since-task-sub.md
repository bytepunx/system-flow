---
id: D-0690
title: Two tasks that change one Go package go in different layers, since task sub-agents editing one package at once break each other's builds and collide on test helper names
kind: decision
sources: [S-0852, S-0746, S-0741, S-0859, S-0862, S-0885, S-0891, S-0923, S-0922, S-0919, S-0943, S-0993, S-1011, S-1012, S-1013, S-1016, S-1021, S-1031, S-1033, S-1034, S-1035, S-1056, S-1072, S-1063, S-1067, S-1087, S-1089, S-1091, S-1102, S-1096, S-1105, S-1130, S-1140, S-1240]
topics: [planning, go, code]
paths: [flai/internal/mcpserver, flai/internal/check, flai/internal/storygit, flai/internal/serve, flai/internal/kluster, flai/cmd, flai/internal/guard, flai/internal/hostapi, flai/internal/upgrade, flai/internal/workitem]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [S-1005, S-1071, S-1072, S-1073, S-1087, S-1089, T-4725, T-4728, T-4729, TH-1721]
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

S-0862 ran both tasks of a layer apart this way, each in a task worktree of its own, and tested them together before closing either, from its narrative (`wip/archive/agents/S-0862.md`, Decisions):

```text
T-3682 and T-3683 ran in parallel, each in its own task worktree (task/T-3682,
task/T-3683), since both build packages serve and kluster; their diffs touched
no common file and were applied to the story worktree as patches, then tested
together (gofmt, vet, golangci-lint, go-test passed) before each close.
```

S-0885 did the same for two tasks that both build and test `flai/cmd`, from its narrative (`wip/archive/agents/S-0885.md`, Decisions):

```text
Layer 2 ran in task worktrees (task/T-3747, task/T-3748), since both build and
test package flai/cmd; their diffs were applied to the story worktree, tested
together, and closed one by one.
```

S-0891 ran a task apart for the same reason across two packages, from its narrative (`wip/archive/agents/S-0891.md`, Decisions):

```text
T-3759 ran in its own task worktree, task/T-3759, because it builds
flai/internal/kluster, which T-3758 changed at the same time. Its two files
were copied onto the story branch, which had not changed flai/internal/serve,
and the task worktree was removed.
```

So two tasks of one package may share a layer when each runs in its own task worktree, their files do not overlap, and the story's agent applies both to the story's worktree and runs the tests over them together before either task closes.

S-0923 took the third way and ran its layer's tasks one at a time, since all three changed one package and each was short, from its narrative (`wip/archive/agents/S-0923.md`, Decisions):

```text
Layer 2 runs one task at a time, not at once: its three tasks all change
package flai/internal/serve, so in one worktree a half-done edit breaks the
others' builds, and separate task worktrees collide on test helper names at
merge. Each task is 20 to 40 minutes, so the time saved is small.
```

So when a layer's tasks share a package and each is short, running them one after the other costs less than task worktrees and their merge.

S-0922 ran its layers one task at a time for the same reason, and for the import seam besides, from its narrative (`wip/archive/agents/S-0922.md`, Decisions):

```text
Each layer's tasks run one at a time, not at once: T-3913 and T-3916 change
package storygit, which T-3914 and T-3915's packages import, and two tasks in
one Go package in one worktree break each other's builds and collide on test
helper names.
```

So the one-at-a-time way also covers a layer where one task changes a package another task's package imports (D-0470).

S-0919 ordered two tasks that share no file one after the other for the same reason, from its narrative (`wip/archive/agents/S-0919.md`, Decisions):

```text
T-3879 and T-3881 share no file but are one Go package, so a half-done edit
of one fails the other's build; they run one after the other in the story's
worktree rather than at once.
```

S-0943 put T-3987 in the layer after T-3986 for the same reason, from its narrative (`wip/archive/agents/S-0943.md`, Decisions):

```text
T-3987 also touches flai/cmd/serve_view.go and serve_settings.go, where settings.get's view is built, and waits for T-3986: both build and test package flai/cmd, and parallel tasks in one Go package collide.
```

S-0993 ran two tasks of package `flai/internal/serve` one after the other for the same reason. From its narrative (`wip/archive/agents/S-0993.md`, Decisions):

```text
T-4160 and T-4163 run one after the other, not at once: both change tests of
the one Go package flai/internal/serve, and a half-done edit of one fails the
other's flai test, and test helpers of two parallel tasks have collided at
merge before.
```

S-1011 took a fourth way: it kept three tasks in one layer in the story's one worktree, though two of them built `flai/internal/serve` and `flai/cmd` imports it, and told each task sub-agent how to live with its siblings' half-done edits. From its narrative (`wip/archive/agents/S-1011.md`, Decisions):

```text
Layer 2's three sub-agents share one worktree, though T-4282 and T-4284 build
flai/internal/serve and flai/cmd imports it. Each is told that a build failure
in a file outside its touches is a sibling's half-done edit, to wait and rerun,
and to give its test helpers names no sibling would use (the I-0409 kind of
collision). Separate worktrees would cost a merge per task for tasks of about
20 minutes each.
```

Its layer's tests then passed over all three tasks' edits together: "ran go-test over 61 packages including serve and cmd with all three tasks' edits in the worktree, and passed." So tasks of one package that share no file may also share a layer in one worktree, when each sub-agent is told to wait and rerun on a build failure outside its touches and to name its test helpers so no sibling's collide, and the story's agent runs the tests over all of them before the layer closes.

S-1012 and S-1013 took the fourth way again. From S-1012's narrative (`wip/archive/agents/S-1012.md`, Decisions):

```text
A layer's tasks share the story's worktree, though flai/cmd imports the
packages the other task of its layer changes: each layer's tasks are told that
a build failure outside their touches may be the sibling's half-done edit, to
wait and run again (delegation.md § As a task sub-agent). Task worktrees would
need a hand merge back, which git.md's sync rule leaves to flai.
```

From S-1013's narrative (`wip/archive/agents/S-1013.md`, Decisions), on two tasks of one package in one layer:

```text
T-4297 and T-4298 both change flai/internal/hostapi. Their files differ, so
they run together, but each sub-agent is told to name its test helpers after
its task so that the package's helpers do not collide.
```

Naming each test helper after its task, as S-1013 did, is a concrete way to keep the helpers of one package's parallel tasks apart.

S-1016 kept the planner's layer of two tasks of package `flai/internal/upgrade` together, from its narrative (`wip/archive/agents/S-1016.md`, Decisions):

```text
Kept the planner's plan: layer 1 holds T-4313 (base.go, the base rendered from
the lock) and T-4314 (provenance.go, the merge and the classes), which share no
path and read nothing of each other, so they run together.
```

Its narrative records no collision between them. So two new files of one package whose code does not call each other's are the lightest case for one layer.

S-1021 put a task in a later layer for the same reason, though the two shared no file, from its narrative (`wip/archive/agents/S-1021.md`, Decisions):

```text
3 T-4338, after T-4336 because upgrade.block runs flai upgrade block and after
T-4337 because both change flai/internal/serve, where parallel tasks collide on
test helpers.
```

S-1031 ran two tasks of one layer apart the same way, since both added tests to `flai/cmd`. From its narrative (`wip/archive/agents/S-1031.md`, Decisions):

> T-4382 and T-4384 ran at once, each in its own task worktree (.flai-cache/worktrees/T-4382 and T-4384, branched from story/S-1031), since both add tests to flai/cmd. Their diffs were carried over with git apply, and the worktrees were removed after.

S-1034 and S-1035 took the two ways side by side. S-1034 ran four tasks of `flai/internal/serve` in one layer, each in its own task worktree. From `wip/archive/agents/S-1034.md`, Decisions:

> four share the flai/internal/serve package, so each runs in its own task worktree (.flai-cache/worktrees/T-nnnn) so that a half-done edit cannot fail a sibling's build

S-1035 kept its layers' tasks in the story's worktree, and gave the one file several of them add constructors to, `flai/internal/actions/action.go`, to a single task of the first layer (`wip/archive/agents/S-1035.md`, Decisions).

S-1056 ran its second layer, three tasks that all change `flai/internal/serve` (T-4485, T-4486, T-4549), in task worktrees too. From its narrative (`wip/archive/agents/S-1056.md`, Decisions):

> Layer 2 ran in task worktrees (delegation convention, same Go package). Their disjoint files were copied into the story worktree rather than merged, so no merge ran by hand.

S-1072 split along the same line, six tasks in four layers. From its narrative (`wip/archive/agents/S-1072.md`, Decisions):

> T-4592 waits for T-4590's copy of an action in the same Go package. [...] The Go and the dashboard chains share no path, so they run together.

S-1063 ran three tasks of `flai/internal/serve` (T-4522, T-4523, T-4524) in task worktrees and copied their disjoint files back. From its narrative (`wip/archive/agents/S-1063.md`, Decisions): "Test helpers get task-specific names to avoid collisions in one package."

S-1067 ran one task of a layer apart because the layer's other tasks import its package, not because they share it. From its narrative (`wip/archive/agents/S-1067.md`, Decisions):

> T-4541 changes flai/internal/workitem, which every other package imports. So it runs in its own worktree (task/T-4541), so that a half-done edit cannot fail T-4543's serve tests or T-4573's harness tests. Its diff is applied back into the story worktree, since the touches are disjoint.

So a task that changes a package most others import, such as `flai/internal/workitem`, is the one to give a worktree of its own, and its siblings can stay in the story's.

S-1087 split seven tasks into seven layers for the same reason. From its narrative (`wip/archive/agents/S-1087.md`, Decisions): "one task each, because each code task edits the same Go package as the one before it and the docs describe the result."

S-1089 kept the planner's six layers of one task each, and cited this entry. From its narrative (`wip/archive/agents/S-1089.md`, Decisions): "T-4690, T-4691, and T-4692 change the same Go package (D-0690), the documents describe what those built, and the timed close-outs need all of it."

S-1091 ran T-4701 and T-4702 in one layer, since they change different packages, though both needed the same new piece of a third. Its agent wrote that piece, `flai/internal/harness/refused_blocks.go`, itself "before layer 3", so that both tasks called one function (`wip/archive/agents/S-1091.md`, Decisions). So code that two tasks of a layer both need is written before the layer starts, not in either task.

S-1102 kept the planner's first layer of three tasks that all change `flai/internal/serve` (T-4752, T-4753, T-4754) together, each in a task worktree. From its narrative (`wip/archive/agents/S-1102.md`, Decisions):

> Each layer 1 task has a worktree of its own: the three edit one Go package, and a half-done edit in a shared worktree would break the others' builds.

It wrote its ADR as `proposed` before that layer, "so that the three layer 1 sub-agents build to one text". So a decision that several tasks of a layer build to is written before the layer starts, as shared code is.

S-1096 kept the planner's order for the same reason. From its narrative (`wip/archive/agents/S-1096.md`, Decisions): "T-4725 and T-4726 run together, one in hostapi and one in cmd and release; T-4727 and T-4728 follow in turn, since both add to the same lists in hostapi".

S-1105 ran T-4766 and T-4767, which share no file, at once. From its narrative (`wip/archive/agents/S-1105.md`, Decisions):

> T-4767 works in a worktree of its own, since both change the Go package `flai/internal/serve` and a half-done edit in one would fail the other's build.

So with two such tasks, one worktree apart is enough: the other task stays in the story's.

S-1130 worked its four tasks itself, one after the other, for this reason among others. From its narrative (`wip/archive/agents/S-1130.md`, Decisions): "each is small, and all but T-4860 are in one Go package, where parallel tasks collide."

S-1140 kept the planner's eleven tasks in seven layers, and changed one order. From its narrative (`wip/archive/agents/S-1140.md`, Decisions): "T-4925 now waits for T-4922 too. Both edit and test the Go package `flai/internal/serve`, and a half-done edit of one would fail the other's tests. It adds no layer." So the tasks of each of its layers shared no path and no Go package, and ran together in the story's worktree.

S-1240 gave the task on `flai/internal/guard` a worktree of its own, as S-1067 did for `flai/internal/workitem`, while its two siblings stayed in the story's. From its narrative (`wip/archive/agents/S-1240.md`, Decisions):

> T-4963 is worked in a worktree of its own, on task/T-4963. serve and cmd build against guard, so a half-done edit there would fail the other two tasks' tests, and the guard that judges this session's calls is built from the story's worktree.

So a task that changes the guard has a second reason to be apart: a half-done guard in the story's worktree would judge the story's own agents.

Sources: S-0852, S-0746, S-0741, S-0859, S-0862, S-0885, S-0891, S-0923, S-0922, S-0919, S-0943, S-0993, S-1011, S-1012, S-1013, S-1016, S-1021, S-1031, S-1033, S-1034, S-1035, S-1056, S-1072, S-1063, S-1067, S-1087, S-1089, S-1091, S-1102, S-1096, S-1105, S-1130, S-1140, S-1240.
