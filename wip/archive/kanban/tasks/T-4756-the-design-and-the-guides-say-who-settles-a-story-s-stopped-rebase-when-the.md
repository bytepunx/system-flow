---
id: T-4756
type: task
nature: remediation
title: The design and the guides say who settles a story's stopped rebase when the merger, or the agent's container, cannot
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:38:50Z
updated: 2026-12-31T13:08:53Z
transitions:
  - to: ready
    at: 2026-12-31T13:03:28Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T13:03:29Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T13:08:53Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [design/system/workflow.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/agent-container.md, design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md, docs/users/flaiover.md]
after: [T-4752, T-4753, T-4754, T-4755]
usage:
  source: log
  seconds: 324
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 206
      output: 28106
      cache_read: 2567039
      cache_write: 363476
      cost: 3.0916
---
# T-4756 The design and the guides say who settles a story's stopped rebase when the merger, or the agent's container, cannot

## Work

Waits for the four code tasks, whose behaviour it describes. Say each fact once, in its own sentence or list item, and link T-4752's ADR.

- `design/system/workflow.md` § "What a landing does to each open story (S-1029)": the merge that stalls and goes to the agent, the start for a later stop, the agent in a container, and the edits a sync of a story in progress keeps.
- `design/system/strategic-agents.md` § "The merger on a story's rebase merge (S-1027)", its **The fallback**: what counts as stalled, and that a block left open on record still waits for the operator.
- `design/system/flai-cli.md`, in its text on the rebase and resolve job, the close-out job, the sync of a story in progress, and the story's agent's start: the function that judges a stall, the close-out request taken as a rebase and resolve, and what is staged on the host.
- `docs/users/flai.md`, in its list of how a rebase and resolve ends: the merge that stalls, and `verify` for an agent in a container.
- `docs/operators/index.md`, beside "When a story lands" and "With the action off": what turning `rebase-merge` off does to a merge that is open.
- `docs/operators/runbooks/agent-container.md`: how an agent in a container settles a stopped rebase in review.

## Done when

- Each document says what flai does after the change, and no sentence in them still says that a merge waits for a merger that cannot run, or that every agent runs `flai stream sync` for the stop.
- A search for `Rebase stopped` across `design/system/` and `docs/` finds no sentence the change made wrong. One found in another file is corrected here too.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
