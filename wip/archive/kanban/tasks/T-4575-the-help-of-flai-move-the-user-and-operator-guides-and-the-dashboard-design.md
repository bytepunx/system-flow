---
id: T-4575
type: task
nature: remediation
title: The help of flai move, the user and operator guides, and the dashboard design describe the thread rule, the awaiting status, and the send-back's resolve
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:20:30Z
updated: 2026-12-30T00:57:30Z
transitions:
  - to: ready
    at: 2026-12-30T00:32:16Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-30T00:32:16Z
    by: agent-S-1067
  - to: done
    at: 2026-12-30T00:57:30Z
    by: agent-S-1067
stream: S-1067
tags: [cli, dashboard]
touches: [flai/cmd/move.go, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/runbooks/change-the-board.md, design/system/flaiover-dashboard.md, design/system/kluster.md]
after: [T-4541, T-4543, T-4572, T-4574]
usage:
  source: log
  seconds: 1514
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 367
      output: 53848
      cache_read: 11359459
      cache_write: 474280
      cost: 5.8742
---
# T-4575 The help of flai move, the user and operator guides, and the dashboard design describe the thread rule, the awaiting status, and the send-back's resolve

## Work

`documentation.md` has the guides change with the behaviour. It waits for the tasks whose behaviour it describes. T-4546 has `workflow.md` and `flai-cli.md`.

- `flai move`'s help: the move to review needs every thread on the story and its tasks resolved. Then write `docs/users/flai-reference.md` again with `make flai-reference`.
- `docs/users/flai.md`: the rule beside the move's others, the awaiting block in the section on blocking, and when each send-back thread resolves, the pull request's and the repeated one's included.
- `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md`: what the card and the story's page say of a story that awaits the operator.
- `docs/operators/index.md`: the block now covers any thread on a story in progress that awaits the operator, whoever opened it.
- `docs/operators/runbooks/change-the-board.md`: what `no-open-question` checks, or the new rule, as T-4570 decided.
- `design/system/kluster.md`: when a failed deploy's and a failed checks run's thread resolves.

## Done when

- No document still says a send-back thread waits for `validate`, or that a repeated send-back's thread stays open once the story is back in review.
- `flai test` on the changed paths passes, `TestReferenceIsCurrent` and the markdown lint among it.

## Notes

Drafted by planner-S-1067.
