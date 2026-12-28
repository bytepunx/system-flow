---
id: T-4452
type: task
nature: improvement
title: The operators guide's I-0490 row is dropped or narrowed, the flai reference lists the method, and I-0490 is closed or updated
status: done
parent: S-1046
owner: alex
created: 2026-12-23T04:02:31Z
updated: 2026-12-25T03:30:22Z
transitions:
  - to: ready
    at: 2026-12-25T03:30:15Z
    by: agent-S-1046
  - to: in-progress
    at: 2026-12-25T03:30:15Z
    by: agent-S-1046
  - to: done
    at: 2026-12-25T03:30:22Z
    by: agent-S-1046
stream: S-1046
tags: [docs]
touches: [flai/cmd/accept.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/workflow.md, docs/operators/index.md, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/summary.md, flaiover/src/lib/server/agent.ts, flai/cmd/queue.go]
after: [T-4450, T-4451]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 409
      output: 35634
      cache_read: 10336033
      cache_write: 323068
      cost: 4.7551
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 8
          cache_read: 19034
          cache_write: 1106
          cost: 0.0076
---
# T-4452 The operators guide's I-0490 row is dropped or narrowed, the flai reference lists the method, and I-0490 is closed or updated

## Work

Criterion 6. It waits for T-4450 and T-4451, which remove the step from the shell.

- `docs/operators/index.md`: drop the I-0490 row of [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell), or narrow it to what stays (a remote that has moved, if S-1030 kept it there), and say where the button is and how to restore a stash.
- `docs/users/flai-reference.md`: list the method.
- Close I-0490 with `flai issue close` if nothing is left, or record what is.

## Done when

- The guide, the reference, and the issue say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
