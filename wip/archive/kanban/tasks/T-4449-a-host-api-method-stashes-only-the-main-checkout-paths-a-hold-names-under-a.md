---
id: T-4449
type: task
nature: improvement
title: A host API method stashes only the main checkout paths a hold names, under a name that says which hold
status: done
parent: S-1046
owner: alex
created: 2026-12-23T04:02:19Z
updated: 2026-12-25T02:01:37Z
transitions:
  - to: ready
    at: 2026-12-25T01:17:11Z
    by: agent-S-1046
  - to: in-progress
    at: 2026-12-25T01:17:11Z
    by: agent-S-1046
  - to: done
    at: 2026-12-25T02:01:37Z
    by: agent-S-1046
stream: S-1046
tags: [cli]
touches: [flai/internal/hostapi/maincheckout.go, flai/internal/hostapi/maincheckout_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go]
usage:
  source: log
  seconds: 2666
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 246
      output: 21461
      cache_read: 7246118
      cache_write: 212416
      cost: 3.2252
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 20
          cache_read: 101871
          cache_write: 21453
          cost: 0.0466
---
# T-4449 A host API method stashes only the main checkout paths a hold names, under a name that says which hold

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the spec in a new `maincheckout.go`, merged in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). It runs `git stash push -m <name> -- <paths>` in the main checkout, with the name naming the hold and the time, and returns the name. Refuse a path that is not among `git status`'s uncommitted changes, and a main checkout that is mid-rebase or mid-merge. It never drops or pops a stash. Give it the host action S-1030 decides.
- Add it to the contract test.

## Done when

- Real-git tests in `maincheckout_test.go` cover a stash of the named paths only, a path that is not changed refused, a rebase in progress refused, and the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.

### Planning

Revisited by planner-S-1046 against ADR-0402 (S-1030), which names no host action for a new method. Assumed: the method takes none, as `accept.run` takes none, since a hand acceptance meets the same dirty-main hold while the merge queue is off. If so, the Done when's "host action off" case has nothing to test; TH on S-1046 asks the operator to confirm. Its follow kind is `run` (`run.status`).
