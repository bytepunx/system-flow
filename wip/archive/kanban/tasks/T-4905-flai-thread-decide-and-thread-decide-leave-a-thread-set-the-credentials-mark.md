---
id: T-4905
type: task
nature: feature
title: flai thread decide and thread_decide leave a thread, set the credentials mark, and name the operator's act
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:19:45Z
updated: 2027-01-01T14:17:48Z
transitions:
  - to: ready
    at: 2027-01-01T14:01:45Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:01:45Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:17:48Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md, docs/operators/settings.md, design/adrs/0435-a-thread-s-wait-goes-on-past-the-delegate-s-leave-and-past-a-decision-whose-act.md, flai/internal/mcpserver/folder.go, flai/internal/metrics/metrics.go]
after: [T-4903, T-4904]
usage:
  source: log
  seconds: 963
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2445
      output: 16592
      cache_read: 1658888
      cache_write: 93516
      cost: 1.3431
---
# T-4905 flai thread decide and thread_decide leave a thread, set the credentials mark, and name the operator's act

## Work

Give the new forms their flags and their tool arguments, over the functions T-4903 writes. It waits for T-4904 too, which regenerates the same two lists of commands and flags.

| Form | What it takes | What it does |
|------|---------------|--------------|
| `--needs-credential "<what>"` | Nothing more | Leaves the thread and marks it |
| `--leave` with `--class` | Each class that fits, and `--reason` | Leaves it because a class is off |
| `--leave` with no class | `--reason` | Leaves it because it is about the delegate itself |
| `--act "<what to do>"`, or `--no-act` | Stands with a decision | Says that an act is left for the operator, or that none is |

- One form to a call. `--leave` and `--needs-credential` are refused together, and with `--confirm` or `--answer`. Neither takes a verdict, since nothing is decided.
- `--act` and `--no-act` stand only with a decision, and not both.
- On a thread that asks for a waiver, and on a permission prompt, flai sets the class of a leave itself, so `--leave` alone means the class there when it is off.
- The same callers as today may use them: the delegate's own session and no other.
- `thread_decide` takes the same by the same names, in the tool's own spelling.
- `flai thread show` prints the mark on the heading of a leave, and says beside a decision whose act still waits that it does.

Regenerate the command reference and the index of flags in the same commit.

## Done when

- Tests make each form by the command and by the tool, and find the same entry and the same JSON.
- Tests refuse each pair of forms that does not go together, `--act` with no decision, and `--leave` with neither a class nor a reason.
- Tests refuse each form to a story's agent, the orchestrator, and the operator's own session, and find nothing written.
- Failure cases are covered: a class that is unknown, a class leave with every class on, no such thread, and a decision on a marked thread that names no act and does not say there is none. Each refusal says what to give instead.
- The story's narrative still shows a thread that was left as open.
- `flai test` passes on the paths, the settings index among them.

## Notes
