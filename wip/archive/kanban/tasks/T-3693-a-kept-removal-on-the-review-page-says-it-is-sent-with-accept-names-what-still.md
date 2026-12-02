---
id: T-3693
type: task
nature: remediation
title: A kept removal on the review page says it is sent with Accept, names what still holds Accept, and survives a reload
status: done
parent: S-0866
owner: alex
created: 2026-12-02T19:32:08Z
updated: 2026-12-02T19:51:15Z
transitions:
  - to: ready
    at: 2026-12-02T19:35:25Z
    by: agent-S-0866
  - to: in-progress
    at: 2026-12-02T19:35:27Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T19:51:15Z
    by: agent-S-0866
stream: S-0866
tags: [flaiover, review]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts]
usage:
  source: log
  seconds: 948
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 13659
      cache_read: 4327476
      cache_write: 89046
      cost: 1.6769
---
# T-3693 A kept removal on the review page says it is sent with Accept, names what still holds Accept, and survives a reload

## Work

I-0438: Keep and Keep the removal only set `kept[path]` in `flaiover/src/lib/components/Review.svelte`. The page sends that reason as `keep_removals` with Accept alone. `load()` resets it, so a reload drops it. While another blocker holds Accept, nothing tells the operator any of this. In S-0065 that blocker was unticked criteria.

- Once a removal is kept, its card says the keep is sent when the story is accepted. The card names what still holds Accept: the other blockers, unticked criteria, the forge, an uncommitted worktree, or a job running. When nothing holds Accept, the card says Accept is ready.
- Keep the reason in the browser's `localStorage`, keyed by the story, the path, and what identifies the undone record, such as the branch head the preview names. `load()` restores it for that record and drops a reason whose record changed. Undo and a successful Accept clear it. Put the storage helper in `flaiover/src/lib/review.ts` with its tests in `flaiover/src/lib/review.test.ts`.
- Test the page in `flaiover/src/lib/components/Review.svelte.test.ts`. Reproduce S-0065: an undone path kept while an unticked criterion holds Accept shows the keep held and names the criterion. The reason survives a fresh mount and is dropped when the undone record changes.

Same layer as T-3692; waits for nothing. It touches no file T-3692 touches.

## Done when

- The kept card says when the keep is sent and what still holds Accept.
- A reload keeps the reason for the same undone record and drops it for a changed one.
- The tests above pass with `flai test` on the changed paths, svelte-check included.

## Notes
