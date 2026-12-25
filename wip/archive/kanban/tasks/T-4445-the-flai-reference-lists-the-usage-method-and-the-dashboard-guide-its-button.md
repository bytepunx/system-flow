---
id: T-4445
type: task
nature: improvement
title: The flai reference lists the usage method and the dashboard guide its button
status: done
parent: S-1044
owner: alex
created: 2026-12-23T04:01:35Z
updated: 2026-12-25T00:32:38Z
transitions:
  - to: ready
    at: 2026-12-25T00:23:51Z
    by: agent-S-1044
  - to: in-progress
    at: 2026-12-25T00:23:51Z
    by: agent-S-1044
  - to: done
    at: 2026-12-25T00:32:38Z
    by: agent-S-1044
stream: S-1044
tags: [docs]
touches: [docs/users/flai-reference.md, docs/users/flaiover.md, flai/cmd/serve_usage.go, docs/operators/index.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, flai/cmd/serve_usage_test.go, docs/users/flai.md]
after: [T-4444]
usage:
  source: log
  seconds: 527
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 339
      output: 12189
      cache_read: 3852082
      cache_write: 143520
      cost: 1.9298
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 5
          cache_read: 59730
          cache_write: 1222
          cost: 0.0229
---
# T-4445 The flai reference lists the usage method and the dashboard guide its button

## Work

Criterion 4. It waits for T-4444, whose button it describes.

- `docs/users/flai-reference.md`, `### flai hostapi`: the method, its host action, and that it runs detached.
- `docs/users/flaiover.md`: **Measure usage** on the charts page.

## Done when

- Both say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
