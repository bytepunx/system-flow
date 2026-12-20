---
id: T-4341
type: task
nature: feature
title: UpgradeBlock folds open beneath a block with its three versions, its actions, and its conversation with the merger
status: done
parent: S-1022
owner: alex
created: 2026-12-19T19:44:31Z
updated: 2026-12-20T07:45:54Z
transitions:
  - to: ready
    at: 2026-12-20T07:35:52Z
    by: agent-S-1022
  - to: in-progress
    at: 2026-12-20T07:35:53Z
    by: agent-S-1022
  - to: done
    at: 2026-12-20T07:45:54Z
    by: agent-S-1022
stream: S-1022
tags: [dashboard]
touches: [flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json]
after: [T-4340]
usage:
  source: log
  seconds: 601
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 59
      output: 25530
      cache_read: 4497156
      cache_write: 108912
      cost: 2.0928
---
# T-4341 UpgradeBlock folds open beneath a block with its three versions, its actions, and its conversation with the merger

## Work

Add `UpgradeBlock.svelte`: a collapsible block showing the base, template, and project text and the merger's note; the buttons its class allows, Restore original, Approve erasure or Approve merge, and Discuss, disabled and naming the host action while it is off; and, under Discuss, the block's conversation with an entry box, the merger's replies appearing as they come. A settled block folds closed in gold. Write its examples file and tests for each class, each button's state, a conversation, and the settled state. It waits for T-4340, whose types and actions it uses.

## Done when

The block renders each class with its actions and conversation and folds gold when settled, its examples pass `components.examples`, and its tests pass.

## Notes
