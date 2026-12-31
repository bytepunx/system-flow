---
id: D-0800
title: A constructor in flai/internal/actions lands in the same task as the host API write it names, since hostapi's contract test builds every example action
kind: decision
sources: [S-1042, S-1040, S-1039, S-1046, S-1092]
topics: [flai, go, code, planning, dashboard]
paths: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/action_spec.go]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: []
cited: [S-1096, T-4724, T-4727, T-4728]
---

# D-0800 A constructor in flai/internal/actions lands in the same task as the host API write it names, since hostapi's contract test builds every example action

S-1042's planner put the host method `forge.push` in one task and the action that names it, `actions.PushStory`, in a later one. The story's agent moved the constructor to the method's task. From `wip/archive/agents/S-1042.md`, Decisions:

> actions.PushStory moves from T-4436 to T-4435: the host API contract test checks every Examples() method is a write, so the constructor lands with the method; T-4480 then serves it, so T-4480 now waits for T-4435.

`flai/internal/hostapi/contract_test.go` takes each action of `actions.Examples()` and `actions.RefusalExamples()`, and fails when its method is not a registered write, or when the method refuses or does not read the action's params. An example whose method has not landed therefore fails its task's close.

S-1039 (`actions.ClearHold`) and S-1040 (`actions.ChecksMove`, `actions.ChecksClear`) also added the constructors in the task that adds the method. The tasks that write the action on a thread or draw it on a page then wait for that one.

The constructor may also land after the method, in a later task: S-1046 added `main.stash` in T-4449 and `actions.SetChangesAside` in T-4450, which waited for it. Only a constructor that lands before its method fails the test.

Since S-1092 ([ADR-0422](../adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md)), `Examples()` is no list to add to. A constructor gives its own example with `example` in an `init` beside it, and the host action it needs with `needs` in an `init` in `contract_test.go`. The contract test still takes every example, so the order of the tasks stays as above.

Sources: S-1042, S-1040, S-1039, S-1046, S-1092.
