---
id: T-3801
type: task
nature: remediation
title: The end-to-end tests check that has-task's refusal of the move into testing names testing
status: done
parent: S-0906
owner: alex
created: 2026-12-09T00:32:37Z
updated: 2026-12-09T01:49:53Z
transitions:
  - to: ready
    at: 2026-12-09T01:49:39Z
    by: agent-S-0906
  - to: in-progress
    at: 2026-12-09T01:49:39Z
    by: agent-S-0906
  - to: done
    at: 2026-12-09T01:49:53Z
    by: agent-S-0906
stream: S-0906
tags: [flai, test]
touches: [flai/cmd/workflow_e2e_test.go, flaiover/src/lib/server/workflow.test.ts]
after: [T-3800]
usage:
  source: log
  seconds: 14
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 346
      cache_read: 252464
      cache_write: 5542
      cost: 0.1018
---
# T-3801 The end-to-end tests check that has-task's refusal of the move into testing names testing

## Work

S-0756's end-to-end tests are where I-0403 was seen: they refuse the move into the added state `testing` with `has-task`, and check only for "needs at least one task". Tighten that check to "needs at least one task before it goes to testing" in both:

- `flai/cmd/workflow_e2e_test.go`, step 4, for `flai move`, `item_move`, and the host's move.
- `flaiover/src/lib/server/workflow.test.ts`, the `item.move` case, against the built flai.

It waits for T-3800, whose wording it checks.

## Done when

- Both tests check that the refusal of the move into `testing` names `testing`.
- `flai test` passes on the changed paths, and the integration tier's `TestWorkflowE2EAStateAddedInTheTemplatesWorkflowFileIsFollowed` passes.

## Notes
