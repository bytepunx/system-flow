---
id: T-4343
type: task
nature: feature
title: The dashboard design and the flaiover guide describe a block on the Upgrade page
status: done
parent: S-1022
owner: alex
created: 2026-12-19T19:44:41Z
updated: 2026-12-20T08:05:34Z
transitions:
  - to: ready
    at: 2026-12-20T08:03:55Z
    by: agent-S-1022
  - to: in-progress
    at: 2026-12-20T08:03:55Z
    by: agent-S-1022
  - to: done
    at: 2026-12-20T08:05:34Z
    by: agent-S-1022
stream: S-1022
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4342]
usage:
  source: log
  seconds: 99
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 49
      output: 21096
      cache_read: 3716105
      cache_write: 89997
      cost: 1.7293
---
# T-4343 The dashboard design and the flaiover guide describe a block on the Upgrade page

## Work

Add a subsection, `Blocks`, under `The Upgrade page` in `design/system/flaiover-dashboard.md`, naming the block actions, the conversation, and the gold settled state; and say in `docs/users/flaiover.md` how to settle a block, in a paragraph of its own apart from S-1020's. It waits for T-4342: it describes the blocks as built.

## Done when

Both documents describe a block's actions, conversation, and settled state as built.

## Notes
