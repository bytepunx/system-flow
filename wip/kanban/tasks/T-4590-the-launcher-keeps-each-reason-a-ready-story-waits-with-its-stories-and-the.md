---
id: T-4590
type: task
nature: remediation
title: The launcher keeps each reason a ready story waits with its stories and the actions its words name, beside the joined waiting text
status: done
parent: S-1072
owner: alex
created: 2026-12-28T23:43:58Z
updated: 2026-12-29T08:22:16Z
transitions:
  - to: ready
    at: 2026-12-29T08:10:17Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T08:10:17Z
    by: system-flow
  - to: done
    at: 2026-12-29T08:22:16Z
    by: agent-S-1072
stream: S-1072
tags: [cli]
touches: [flai/internal/serve/agents_state.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go]
usage:
  source: log
  seconds: 719
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 76
      output: 4254
      cache_read: 790408
      cache_write: 58415
      cost: 0.6026
    - model: claude-sonnet-5-6
      input: 16
      output: 10789
      cache_read: 475876
      cache_write: 110884
      cost: 0.4327
---
# T-4590 The launcher keeps each reason a ready story waits with its stories and the actions its words name, beside the joined waiting text

## Work

A look's `skips` joins every reason into `AgentState.Waiting`, so no action can travel with one.

- Give `AgentState` in `agents_state.go` a list beside `Waiting`, `waits` in JSON, left out when empty. Each entry has `why`, one reason's words; `stories`, the IDs of the stories it is about; and `actions`, the steps its words name, left out when there are none. One reason may cover several stories, such as a full in-progress limit.
- Have `skips.add` take a reason's actions, and `say` write the list in the same `updateAgent` as `Waiting`. `Waiting` stays the same words joined with "; ", for a dashboard older than this.
- `tried` gives `actions.RestartAgent(story)`.
- A story held by the host's budget state gives `actions.ClearHold` for the state's provider, since `budgetHeldWhy` names **Clear the hold**.
- The other reasons name no step that a button can take, and carry none: a hold, no room, review full, the agent action off, `agent.enabled` false, an agent that runs elsewhere, one that waits for an answer, and a held start.
- `AgentState.clone` copies the list deep, each action's params too, as S-0603 asks.

The words do not change, and neither does what a look logs.

It waits for no task. The story itself waits for S-1056, whose `actions.RestartAgent` and whose words in `tried` it uses.

## Done when

- A test in `agents_launch_test.go` or `agents_test.go` reproduces I-0563: a look over a ready story that has had its agent leaves an entry in the state that names the story, has the words of `tried`, and carries `agent.restart` with the story as its `id`.
- A test finds **Clear the hold**, with the provider, on the reason of a story the budget state holds, and finds no action on a reason that names no step.
- A test shows that a reason over two stories lists both, and that a later look with nothing waiting clears the list and `Waiting` together.
- A test shows that a change to a cloned state's list, an action's params included, leaves the original as it was.
- The tests that read `Waiting` pass unchanged.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1072.
