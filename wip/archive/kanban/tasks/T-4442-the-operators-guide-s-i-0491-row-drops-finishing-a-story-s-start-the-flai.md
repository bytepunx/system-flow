---
id: T-4442
type: task
nature: improvement
title: The operators guide's I-0491 row drops finishing a story's start, the flai reference lists the method, and I-0491 records it
status: done
parent: S-1043
owner: alex
created: 2026-12-23T04:01:12Z
updated: 2026-12-25T01:35:11Z
transitions:
  - to: ready
    at: 2026-12-25T01:25:34Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T01:25:34Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T01:35:11Z
    by: agent-S-1043
stream: S-1043
tags: [docs]
touches: [docs/operators/index.md, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, flai/cmd/stream.go, design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md]
after: [T-4440, T-4441, T-4498, T-4499, T-4500]
usage:
  source: log
  seconds: 577
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 98
      output: 25735
      cache_read: 5470183
      cache_write: 283104
      cost: 3.1328
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 74
          cache_read: 324335
          cache_write: 34532
          cost: 0.1352
---
# T-4442 The operators guide's I-0491 row drops finishing a story's start, the flai reference lists the method, and I-0491 records it

## Work

Criterion 6. It waits for the tasks before it, which remove the step from the shell.

- `docs/operators/index.md`: drop "finish a story's start that a crash cut short" from the I-0491 row of [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell), and say where the button is.
- `docs/users/flai-reference.md` is generated from command help (TH-1588): name `stream.open` in `flai stream open`'s help in `flai/cmd/stream.go`, then run `make flai-reference`.
- `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md`: the item page's **Open the narrative**. `design/system/flai-cli.md`: the method beside `flai stream open`.
- Record on I-0491 that this step has a button; it stays open for backing up the host's state and rotating the credential.

## Done when

- The guide, the reference, the design, and the issue say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1043 as TH-1589 agreed: the reference is regenerated from `flai/cmd/stream.go`, and the dashboard and CLI design are named. Revised again as TH-1610 agreed: criterion number, and it waits for all the tasks before it.
