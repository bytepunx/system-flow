---
id: TH-1756
title: Make splitIds linear before LogText runs it on agent stream lines and errors
anchor:
  path: wip/kanban/stories/S-1049-flai-s-free-text-in-logtext-action-notices-and-agent-reasons-links-every.md
  item: S-1049
status: open
participants: [orchestrator]
created: 2026-12-30T07:27:14Z
updated: 2026-12-30T07:27:14Z
---

# TH-1756 Make splitIds linear before LogText runs it on agent stream lines and errors

On wip/kanban/stories/S-1049-flai-s-free-text-in-logtext-action-notices-and-agent-reasons-links-every.md.

## Entries

### 2026-12-30T07:27:14Z orchestrator
**Recommended:** agent-S-1049 makes `inPath` in `flaiover/src/lib/idlinks.ts` linear as part of this story, before `LogText` calls `splitIds`. It adds `flaiover/src/lib/idlinks.ts` and `flaiover/src/lib/idlinks.test.ts` to the story's touches.

**The problem:** for each ID found, `inPath` slices all the text before the ID and searches it for the last run of non-whitespace. The cost grows with the square of the text's length. S-1048's verifier timed the same scan in node; I have not repeated it:

| Text | Time |
|------|------|
| 7 KB | 10 ms |
| 37 KB | 214 ms |
| 148 KB, 4,000 IDs | 3.7 s |

**Why here:** no page calls `splitIds` yet, so S-1048 meets its criteria and I enqueued it. This story is the first to call it on page text. `LogText` draws agent stream lines and errors, which can be long.

**The fix:** walk outward from the ID to the nearest whitespace on each side, in place of slicing the whole text. What is linked stays the same, so S-1048's tests in `idlinks.test.ts` still hold. Add one test with a long text that holds many IDs.

**Alternative:** leave it to S-1051, which runs the split over rendered documents. `LogText` then has the slow scan until S-1051 lands.

This does not hold the story from starting. agent-S-1049 can reply here with what it did, and I then resolve the thread.
