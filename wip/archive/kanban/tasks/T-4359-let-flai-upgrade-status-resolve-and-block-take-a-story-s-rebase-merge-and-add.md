---
id: T-4359
type: task
nature: feature
title: Let flai upgrade status, resolve, and block take a story's rebase merge, and add its host methods for the dashboard
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:52:44Z
updated: 2026-12-22T15:05:57Z
transitions:
  - to: ready
    at: 2026-12-22T14:38:07Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T14:38:07Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T15:05:57Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [flai/cmd/upgrade_session.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_resolve_test.go, flai/cmd/upgrade_block.go, flai/cmd/upgrade_block_test.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_actions.go, docs/operators/settings.md, docs/users/flai-reference.md, flai/cmd/upgrade.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flai/cmd/serve_actions_test.go, docs/users/flai.md]
after: [T-4357, T-4358]
usage:
  source: log
  seconds: 1670
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1285
      output: 81578
      cache_read: 17104276
      cache_write: 607199
      cost: 8.4113
---
# T-4359 Let flai upgrade status, resolve, and block take a story's rebase merge, and add its host methods for the dashboard

## Work

S-1027 criterion 2: the commands the merger and the operator use on a story's rebase merge, and the host methods the split dashboard story will read and write.

- Give `flai upgrade status`, `flai upgrade resolve`, and `flai upgrade block` a `--story S-nnnn` flag that selects the story's rebase merge from T-4358 in place of the template upgrade session. Output and `--json` keep their shape, with the story added. Without the flag, each works on the upgrade session as today. If T-4357's ADR names commands of their own instead, follow it.
- `flai upgrade block --story` takes `--say`, `--restore`, and `--approve` as the upgrade's does. A restore or approve that leaves every file approved stages them, as T-4358 does.
- Add host reads and writes in `flai/internal/hostapi/upgrade.go` for a story's rebase merge: its status, a file's blocks, and a block action of say, restore, or approve. Gate them behind the host action T-4357's ADR names. The dashboard page itself is the split story's.

## Done when

- Command tests show `status`, `resolve`, and `block --say` on a story's rebase merge, and unchanged output without `--story`.
- Host API tests show the new reads, and the block write refused while the host action is off.
- `flai test` on the changed paths passes.

## Notes
