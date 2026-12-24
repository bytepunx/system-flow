---
id: T-4378
type: task
nature: research
title: "Write the ADR: a step the operator is told to take is an action, its shape, where it rides, and how the dashboard follows it"
status: done
parent: S-1030
owner: alex
created: 2026-12-23T03:49:16Z
updated: 2026-12-23T04:43:07Z
transitions:
  - to: ready
    at: 2026-12-23T04:41:53Z
    by: agent-S-1030
  - to: in-progress
    at: 2026-12-23T04:43:02Z
    by: agent-S-1030
  - to: done
    at: 2026-12-23T04:43:07Z
    by: agent-S-1030
stream: S-1030
tags: [dashboard, cli]
touches: [design/adrs/README.md]
after: [T-4377]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 45
      output: 31017
      cache_read: 1862940
      cache_write: 166186
      cost: 0.1739
    - model: claude-opus-5-5
      input: 66
      output: 5021
      cache_read: 686568
      cache_write: 32857
      cost: 0.4726
---
# T-4378 Write the ADR: a step the operator is told to take is an action, its shape, where it rides, and how the dashboard follows it

## Work

Criteria 2, 3, and 4. It waits for T-4377, since the ADR's choices rest on the full inventory.

- Write the ADR with `flai adr new`. It refines ADR-0385 and links ADR-0357, ADR-0039, and the decisions of each status it names. 0402 is a prediction; take the next free number.
- The shape of an action: host API method, parameters, label, the host action it needs, and a follow kind that names its status. Decide whether flai validates an action against the registry in `flai/internal/hostapi/writes_methods.go` when it writes one.
- Where it rides: on a thread entry (`flai/internal/threads/threads.go`'s `Entry`, and how it is stored in the thread's markdown so that `flai thread show` and the MCP `thread_get` keep it), on a send-back, in `channel.Error.data` for a refusal (beside `notEnabled`'s `{action, enable}`), and on a page notice in flaiover.
- The words beside it: the operator reads a description with no command to type; a story's agent keeps the commands it runs (epic outcome 5). Decide whether that means two texts or one text with the actions apart.
- How each is followed: map each existing method to its status and event. For methods without one, decide on a generic run record the host API keeps and serves (a read such as `action.status` and an event over the dashboard's WebSocket), or on another mechanism.
- A button's host action off: name it, and offer **Turn on** while `settings` is on. List what stays in a shell and why.
- Consider and record the alternatives: prose with links, a button only on the dashboard's side keyed by text, and a page per action.

## Done when

- The ADR exists, is listed in `design/adrs/README.md`, and answers each point above.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
