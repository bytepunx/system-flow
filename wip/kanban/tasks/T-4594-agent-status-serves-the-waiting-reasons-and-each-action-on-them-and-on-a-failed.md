---
id: T-4594
type: task
nature: remediation
title: agent.status serves the waiting reasons, and each action on them and on a failed run, with the host action it needs and whether that is on
status: done
parent: S-1072
owner: alex
created: 2026-12-28T23:44:30Z
updated: 2026-12-29T09:00:57Z
transitions:
  - to: ready
    at: 2026-12-29T08:46:45Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T08:46:45Z
    by: system-flow
  - to: done
    at: 2026-12-29T09:00:57Z
    by: agent-S-1072
stream: S-1072
tags: [cli]
touches: [flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/hostapi.go]
after: [T-4590, T-4592]
usage:
  source: log
  seconds: 852
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 109
      output: 6099
      cache_read: 1133290
      cache_write: 83756
      cost: 0.864
---
# T-4594 agent.status serves the waiting reasons, and each action on them and on a failed run, with the host action it needs and whether that is on

## Work

The `Agent` function in `flai/cmd/serve_actions.go` builds the state `agent.status` answers, key by key, so `waits` reaches the dashboard only once it is added there.

- Add `waits` beside `waiting`, each entry with `why`, `stories`, and `actions`.
- Serve every action as `threads.list` serves an entry's: `host_action`, and `enabled` for the project. `serveActions` in `writes_outcome.go` makes them and is not exported, so export it or give the command another way to it.
- Do the same for the actions a run carries, in `running`, `last`, and `stories`. The dashboard takes an action without `enabled` as one it may run, so none may leave flai as it was recorded. `agents.json` keeps them as recorded, with neither field.
- `waits` is left out when no story waits, and `waiting` keeps its words.
- The comments on `agent.status` in `hostapi.go` name `waits` and a failed run's actions.

It waits for T-4590 and T-4592, whose fields it serves.

## Done when

- A test in `serve_actions_test.go` asks `agent.status` of a project whose ready story has had its agent, and finds `agent.restart` for the story under `waits`, with `host_action` `agent` and `enabled` true.
- The same test finds a failed start's actions on the story's run and on `last`, with `enabled` false for one whose host action is off, such as `host` for **Start the MCP server**.
- A test finds no `waits` when no story waits, and `waiting` unchanged beside `waits` when one does.
- `agent.status` with `finished` and without answers the same `waits`.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1072.
