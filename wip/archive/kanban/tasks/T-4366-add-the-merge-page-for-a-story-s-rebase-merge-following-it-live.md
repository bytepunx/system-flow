---
id: T-4366
type: task
nature: feature
title: Add the merge page for a story's rebase merge, following it live
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:27Z
updated: 2026-12-23T01:29:09Z
transitions:
  - to: ready
    at: 2026-12-23T01:16:17Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T01:16:17Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:29:09Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard]
touches: ["flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts]
after: [T-4363, T-4364, T-4365]
usage:
  source: log
  seconds: 772
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 626
      output: 55700
      cache_read: 8723654
      cache_write: 298284
      cost: 4.6549
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 4
          cache_read: 15728
          cache_write: 413
          cost: 0.006
---
# T-4366 Add the merge page for a story's rebase merge, following it live

## Work

S-1028 criteria 1 and 2: the page itself, at `/merge/[id]`, in `flaiover/src/routes/merge/[id]/+page.svelte`.

- The page shows the story's rebase merge as the Upgrade page shows a session. A line names the story, its round, main's commit, and the commit being replayed. The rail lists the conflicting files, and the file in view shows its lines and its blocks. Use `UpgradeRail`, `UpgradeFile`, and `UpgradeBlock` with the story's side names from T-4363, never copies of them.
- Each block shows the base, main's, and the story's text, and the merger's note or decision. On a block the operator can Discuss, Restore original, or Approve, through T-4364's routes. A block left open shows that it waits for the operator.
- There is no Start, Accept all, Finish, or Abandon: flai starts a merge and continues the rebase once every file is approved (approval B on TH-1567). While no merge is open, the page says so and links the story's review page or item page.
- With the gating host action off, the writes are disabled and a notice names the action and links the Features page, as the Upgrade page's does.
- The page follows T-4365's notices for its own story through `listen()` in `$lib/events.ts`, with no timer. Each notice reads the status again, and reads the file in view again when the notice names it. Carry the story from the notice through `flaiover/src/lib/server/agent.ts` and `events-socket.ts`, so that a page ignores another story's notices and the Upgrade page ignores every story's.
- It waits for T-4363's shared views, T-4364's routes, and T-4365's notices, which it builds on.

## Done when

- `merge.svelte.test.ts` shows the page with no merge, with open and settled blocks, a block's Discuss, Restore, and Approve, the host action off, and a notice for its own story and for another.
- `agent.test.ts` and `events.test.ts` cover the notice's story.
- `template-upgrade.svelte.test.ts` passes unchanged.
- `flai test` on the changed paths passes, `svelte-check` and `design-routes` included.

## Notes
