---
id: T-4717
type: task
nature: improvement
title: flai serve closes a dated block when its date comes and starts the story's agent once a lane is free
status: done
parent: S-1094
owner: alex
created: 2026-12-30T12:53:13Z
updated: 2026-12-30T13:57:18Z
transitions:
  - to: ready
    at: 2026-12-30T13:30:45Z
    by: agent-S-1094
  - to: in-progress
    at: 2026-12-30T13:30:46Z
    by: agent-S-1094
  - to: done
    at: 2026-12-30T13:57:17Z
    by: agent-S-1094
stream: S-1094
tags: [cli]
touches: [flai/internal/serve/dated_block.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/agents_launch.go, design/system/agent-coordination.md, design/system/agent-narrative.md, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go]
after: [T-4716]
usage:
  source: log
  seconds: 1591
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 403
      output: 15815
      cache_read: 3522753
      cache_write: 139445
      cost: 2.1355
---
# T-4717 flai serve closes a dated block when its date comes and starts the story's agent once a lane is free

## Work

Waits for T-4716, whose reading of the reason tells a dated block from any other and whose write puts the story in ready.

- `flai/internal/serve/dated_block.go`: close the open interval of each open story whose block's date has come, with `workitem.UnblockItem` at the look's time. Read the story again just before the write, as `markAwaiting` does, and log the story, the date, and the time.
- Call it from `look` in `flai/internal/serve/agents_launch.go` beside `markAwaitingAll`, before the ready stories are read for the starts, and whether or not the `agent` host action is on.
- `judgeIn`, in the same file: a run that ends with its story in a queue state under a dated block has worked. It says the date it waits for, so the card shows no failed agent for a story that only waits.
- Start nothing new for it. Once unblocked, the story's last run started before the story entered ready, so `look` starts an agent as for any story moved back to ready. Confirm that with a test rather than add a path.

## Done when

- A test reproduces I-0512 and fails without this story's change: with an in-progress limit of 1, a story whose agent blocks it until a date leaves the lane, and the next ready story's agent starts at the next look.
- At the first look past the date the block is closed, and the agent starts once the lane is free. While the lane is full or review is full it waits, unblocked.
- Before the date nothing is closed or started. A block with no date, and flai serve's own awaiting block, are left as they are.
- `flai serve` started after the date closes the block at its first look.
- A story that cannot be read or written is warned of, and the look goes on with the others.
- A run that ended under a dated block is not shown failed. One that ended in ready under a block with no date still is.
- `flai test race` passes on the change to the look.

## Notes
