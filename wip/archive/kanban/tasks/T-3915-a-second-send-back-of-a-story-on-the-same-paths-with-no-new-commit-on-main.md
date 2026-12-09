---
id: T-3915
type: task
nature: remediation
title: A second send-back of a story on the same paths with no new commit on main outside flai's own escalates to the operator
status: done
parent: S-0922
owner: alex
created: 2026-12-09T17:36:44Z
updated: 2026-12-09T21:57:04Z
transitions:
  - to: ready
    at: 2026-12-09T21:16:09Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T21:16:09Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T21:57:03Z
    by: agent-S-0922
stream: S-0922
tags: [flai, flai-serve, send-back]
touches: [flai/internal/storygit/conflicts.go, flai/internal/storygit/conflicts_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/cmd/accept.go, flai/internal/serve/resolvejob.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob_test.go]
after: [T-3914]
usage:
  source: log
  seconds: 2454
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 713
      output: 60651
      cache_read: 9906113
      cache_write: 824387
      cost: 7.5557
---
# T-3915 A second send-back of a story on the same paths with no new commit on main outside flai's own escalates to the operator

## Work

Settle criterion 3. It waits for T-3914, which changes the same send-back code in `sendback.go`, `accept.go`, and `resolvejob.go`.

- In `flai/internal/storygit/conflicts.go`, record main's head commit on each conflict line (a new field, left out when empty, so older lines still read).
- In `flai/internal/sendback/sendback.go`, at a send-back on a rebase conflict, read the story's earlier conflict lines of the same `where` (accept, or the rebase and resolve job's): when one names the same paths and every commit on main between its head and this one changes only the folders flai writes (`wip/` and the design folder's `digest/`, `analysis/`, and `issues/`, as ADR-0342 counts them), mark the send-back a repeat. Write on its thread an entry to the operator naming the paths, both send-backs, and that the agent's rebase cannot settle them alone, so the thread awaits the operator.
- In `flai/internal/serve/agents_restart.go`, `resolveAcceptSentBack` leaves a repeat's thread open when the story returns to review; it resolves the others as today.
- Pass main's head from `sendBackUnsettled` in `flai/cmd/accept.go` and from the job's send-back in `flai/internal/serve/resolvejob.go`.
- Tests: a repeat over a main that gained only `wip/` commits escalates and stays open in review; a repeat after a code commit on main, or on other paths, resolves as today.

## Done when

- The tests above pass.
- `flai test flai/internal/storygit flai/internal/sendback flai/internal/serve flai/cmd` passes.

## Notes
