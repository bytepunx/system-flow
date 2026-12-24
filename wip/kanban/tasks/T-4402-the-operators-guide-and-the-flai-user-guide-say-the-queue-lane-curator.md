---
id: T-4402
type: task
nature: improvement
title: The operators guide and the flai user guide say the queue, lane, curator, strategic agent, forge, and close-out threads carry buttons
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:53Z
updated: 2026-12-24T17:50:27Z
transitions:
  - to: ready
    at: 2026-12-24T17:50:21Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T17:50:21Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:50:27Z
    by: agent-S-1034
stream: S-1034
tags: [docs]
touches: [design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [T-4398, T-4399, T-4400, T-4401, T-4483]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 753
      cache_read: 200572
      cache_write: 7177
      cost: 0.0965
---
# T-4402 The operators guide and the flai user guide say the queue, lane, curator, strategic agent, forge, and close-out threads carry buttons

## Work

Criterion 6. It waits for T-4398, T-4399, T-4400, and T-4401, whose threads it describes.

- Where `docs/operators/index.md` and `docs/users/flai.md` tell the operator to run `flai queue resume`, `flai release --pending`, `flai curate`, `flai serve enable <action>`, `flai accept`, `flai story start`, or `flai verify` after one of these threads, say the thread's button does it. Keep the command where a document is for a shell user or a story's agent.

## Done when

- The two documents say what the threads now carry.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
