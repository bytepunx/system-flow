---
id: T-4312
type: task
nature: feature
title: Settle the ADR's choices with the operator and accept it
status: done
parent: S-1015
owner: alex
created: 2026-12-19T19:41:55Z
updated: 2026-12-19T20:51:39Z
transitions:
  - to: ready
    at: 2026-12-19T19:57:49Z
    by: agent-S-1015
  - to: in-progress
    at: 2026-12-19T20:50:47Z
    by: agent-S-1015
  - to: done
    at: 2026-12-19T20:51:39Z
    by: agent-S-1015
stream: S-1015
tags: [cli, dashboard, template]
touches: [design/adrs/README.md, design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md]
after: [T-4311]
usage:
  source: log
  seconds: 52
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 6096
      cache_read: 1872738
      cache_write: 60927
      cost: 0.9839
---
# T-4312 Settle the ADR's choices with the operator and accept it

## Work

Open one thread on S-1015 that asks the operator each of the seven choices, the recommendation first, citing the proposed ADR. Write the answers into the ADR with their alternatives, and accept it with `flai adr accept`. It waits for T-4311, whose proposed ADR the thread asks about.

## Done when

Every choice is answered on the thread, the ADR records each answer, and the ADR is accepted.

## Notes
