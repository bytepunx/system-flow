---
id: T-4437
type: task
nature: improvement
title: The review page's forge status draws Push to the forge and follows the pull request after it
status: done
parent: S-1042
owner: alex
created: 2026-12-23T04:00:39Z
updated: 2026-12-25T00:27:43Z
transitions:
  - to: ready
    at: 2026-12-25T00:23:15Z
    by: agent-S-1042
  - to: in-progress
    at: 2026-12-25T00:23:15Z
    by: agent-S-1042
  - to: done
    at: 2026-12-25T00:27:43Z
    by: agent-S-1042
stream: S-1042
tags: [dashboard]
touches: [flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, design/components/flaiover/src/lib/components/ForgeStatus.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/api/items/[id]/forge/+server.ts"]
after: [T-4435, T-4480]
usage:
  source: log
  seconds: 268
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 221
      output: 4776
      cache_read: 1731086
      cache_write: 46619
      cost: 0.7511
---
# T-4437 The review page's forge status draws Push to the forge and follows the pull request after it

## Work

Criteria 3 and 4 (the button). Waits for T-4435, whose method the button runs, and T-4480, whose `forge.status` answer says when a push is due and serves its action.

- `/api/items/[id]/forge/+server.ts`: its comment gives the answer's new keys, `push`, `push_due`, and `actions`.
- `ForgeStatus.svelte`: takes the push state and its served actions as an optional prop. Where actions are given, it draws them with S-1032's `Actions.svelte`, above the pull request. When an action's run ends (`onEnded`), it asks its parent to read `forge.status` again, so the pull request's status follows the push. It says, in a line, what the last push did when it failed or was skipped (its reason), and when it pushed.
- `Review.svelte`: passes the push state and actions from `/api/items/[id]/forge` to ForgeStatus, and reads that route again when ForgeStatus asks. Show ForgeStatus where a push is due even when no pull request has been read yet. The item page (`/items/[id]`) is left as it is: the prop is optional.
- `design/components/flaiover/src/lib/components/ForgeStatus.examples.json`: an example with a push due and its action.

## Done when

- `ForgeStatus.svelte.test.ts` finds Push to the forge where actions are given and none where not, and the read again after the run ends; `Review.svelte.test.ts` finds the button on a story with a push due and no pull request.
- `flai test` on the changed paths passes, svelte-check included.

## Notes

Drafted by planner-E-0043; revised by agent-S-1042 for T-4480's served action.
