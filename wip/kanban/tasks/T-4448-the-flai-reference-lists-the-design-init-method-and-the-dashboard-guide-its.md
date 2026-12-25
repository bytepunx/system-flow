---
id: T-4448
type: task
nature: improvement
title: The flai reference lists the design init method and the dashboard guide its button
status: done
parent: S-1045
owner: alex
created: 2026-12-23T04:01:57Z
updated: 2026-12-25T02:01:35Z
transitions:
  - to: ready
    at: 2026-12-25T01:58:56Z
    by: agent-S-1045
  - to: in-progress
    at: 2026-12-25T01:58:57Z
    by: agent-S-1045
  - to: done
    at: 2026-12-25T02:01:35Z
    by: agent-S-1045
stream: S-1045
tags: [docs]
touches: [docs/users/flai-reference.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/settings.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/operators/index.md]
after: [T-4447]
usage:
  source: log
  seconds: 158
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 214
      output: 11512
      cache_read: 3737730
      cache_write: 117333
      cost: 1.7493
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 19239
          cache_write: 783
          cost: 0.0075
---
# T-4448 The flai reference lists the design init method and the dashboard guide its button

## Work

Criterion 4. It waits for T-4447, whose button it describes.

- `docs/users/flai-reference.md`, `### flai hostapi`: the method and its host action.
- `docs/users/flaiover.md`: **Start the design system** on the design page.

## Done when

- Both say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
