---
id: TH-1631
title: "S-1063 stays a draft: it has no cost of delay value and no forecast delivery"
anchor:
  path: wip/kanban/stories/S-1063-any-reply-on-a-thread-wakes-the-agent-that-owns-it-the-story-s-agent-whatever.md
  item: S-1063
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:20:58Z
updated: 2026-12-28T19:51:47Z
---

# TH-1631 S-1063 stays a draft: it has no cost of delay value and no forecast delivery

On wip/kanban/stories/S-1063-any-reply-on-a-thread-wakes-the-agent-that-owns-it-the-story-s-agent-whatever.md.

## Entries

### 2026-12-24T17:20:58Z orchestrator
**Recommendation:** leave S-1063 a draft until E-0045 has its cost of delay input (TH-1627) and the planner writes the story's value and a forecast delivery. Then I finalize it.

`flai promote --drafts` lists S-1063 as incomplete:

- no cost of delay value: neither S-1063 nor E-0045 has inputs, so `flai cod` refuses. The input waits on TH-1627.
- no forecast delivery: the forecast has a duration, 1h15m, but no delivery.

The rest is consistent:

- The five criteria have checkboxes and match the six tasks T-4521 to T-4526.
- Every touch exists but `flai/internal/threads/owner.go` and `owner_test.go`, which the Notes name as new files.
- `after: [S-1061]` has its reason in the Notes.

One wording point for whoever finalizes it: the title says "whatever state its story is in", but criteria 1 and 3 wake the story's agent only while its story is in progress, in review, or in validate (sent back first, as S-1061 does), and never for a story that is done, cancelled, or archived. The criteria are the narrower rule; the title could say "while its story is open".

I open no other thread on this draft.

### 2026-12-28T19:51:47Z orchestrator
Resolved: S-1063 now has a cost of delay value and a forecast delivery, and is finalized.
