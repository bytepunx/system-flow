---
id: T-4579
type: task
nature: remediation
title: The review page counts a waived criterion as satisfied, and a waiver given there turns Accept on with no reload
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:25Z
updated: 2026-12-29T06:39:16Z
transitions:
  - to: ready
    at: 2026-12-29T06:22:52Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T06:22:52Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T06:39:16Z
    by: agent-S-1070
stream: S-1070
tags: [dashboard]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/waivers.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/CriterionWaiver.svelte, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md]
after: [T-4577]
usage:
  source: log
  seconds: 984
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 194
      output: 14405
      cache_read: 1654619
      cache_write: 188936
      cost: 1.7136
---
# T-4579 The review page counts a waived criterion as satisfied, and a waiver given there turns Accept on with no reload

## Work

It waits for T-4577, whose ADR says when a criterion is satisfied. It needs no flai code of T-4578: the page's tests mock flai's preview.

- `flaiover/src/lib/review.ts`: `acceptHolds` names each unticked criterion in place of flai's `<id> has unchecked acceptance criteria`. It names the waived ones too, since `AcceptState.criteria` carries no waiver. Give it what `openCriteria` (`waivers.ts`) knows, so that it names only a criterion neither ticked nor waived.
- `flaiover/src/lib/components/Review.svelte`: a waiver given or ended calls `readItem`, which reads the item and nothing else, so the preview keeps its old blocker and Accept stays off. Read the preview again too, and the lane and the queue where the page shows them. A preview that fails to load shows its error, as `loadPreview` does.
- The criteria section shows a waived criterion apart from an unsatisfied one, in its mark, in its words for a screen reader, and in the count, such as `2 of 3 checked, 1 waived`.
- Correct the words that say a waiver is only for review: the item page's line under **Unticked criteria**, the reason field's placeholder in `CriterionWaiver.svelte`, and the comment at the head of `waivers.ts`.
- `design/system/flaiover-dashboard.md`: the `/review/:id` row and the `POST /api/items/:id/criteria` row.

S-1066 makes the same page follow every change to the story by its events. This task needs only the page's own waiver. If S-1066 has landed, use its reads and add none.

Tests:

- `acceptHolds` names nothing for a waived criterion, and only the unwaived one when both are there.
- On the review page, a waiver given turns Accept, or Approve with the lane, on with no reload, and a waiver ended turns it off.
- A refused waiver changes nothing on the page but its message.
- An unticked criterion with no waiver keeps the button off.

## Done when

- The cases above are tested and pass.
- The review page and the item page say nothing that limits a waiver to review.
- `flai test` passes on the changed paths, `svelte-check` and `design-routes` included.

## Notes

Drafted by planner-S-1070.
