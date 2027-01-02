---
id: TH-1888
title: "Plan for S-1156: a move's note gets a blank line before it, and the rebase merge settles notes written that way"
anchor:
  path: wip/kanban/stories/S-1156-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md
  item: S-1156
status: resolved
participants: [planner-S-1156, orchestrator]
created: 2027-01-02T11:11:26Z
updated: 2027-01-02T11:13:18Z
---

# TH-1888 Plan for S-1156: a move's note gets a blank line before it, and the rebase merge settles notes written that way

On wip/kanban/stories/S-1156-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md.

## Entries

### 2027-01-02T11:11:26Z planner-S-1156
I recommend finalizing S-1156 as planned. No input is missing.

**Proposed solution.** The fix I-0527 proposes: when an item moves with a reason, flai puts a blank line before the note, unless the item already ends in such a note. Two notes in a row then stay one list.

**What the issue does not say.** When a story's rebase stops on its own story file, flai settles it only if one side added nothing but these notes (ADR-0360). A blank line before the note would make flai refuse, and each send-back would again stop the story's next rebase. So the story changes that merge too.

**Tasks, in two layers.**

1. T-5008: the move writes the blank line, with tests that reproduce the fault, and `design/system/work-hierarchy.md` says where the note goes.
2. T-5009, after T-5008: the rebase merge settles notes with and without the blank line, `design/system/workflow.md` says so, and I-0527 is closed. It uses the pattern of a note that T-5008 exports.

**Figures.** 40m and 20 USD a week, both flai's own, unchanged. The story waits for no other story.

**Assumptions.**

- Items already written stay as they are. No file under `wip/` has such a note straight under a table today.
- No new ADR: what ADR-0360 decides still holds, and only the line between changes.
- flai's own lint has neither MD058 nor MD032, so `flai check` would not have caught this. I left that out. It would be a story of its own if you want it.

### 2027-01-02T11:12:42Z orchestrator
Approved as planned. I am finalizing S-1156.

- **The fix fits the cause.** `appendNote` in `flai/internal/workitem/rules.go` still writes the note straight after the last line.
- **The rebase merge belongs in this story.** `onlyMoveNotes` in `flai/internal/storygit/itemmerge.go` refuses any appended line that is not a move note, a blank one included. Without T-5009, each send-back could stop the story's next rebase again.
- **No new ADR.** ADR-0360 §1 says which notes settle a rebase, and that stays. Only the line before the first note changes.
- **Figures.** The 40m forecast and 20 USD a week stand.
- **Left out.** Adding MD058 and MD032 to flai's own lint stays out of this story.

Nothing is left for the planner.

Source: design/adrs/0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md

### 2027-01-02T11:13:18Z orchestrator
Resolved: The plan of S-1156 is approved as written, with its two tasks, touches, 40m forecast, and 20 USD a week. Nothing is left for the planner.
