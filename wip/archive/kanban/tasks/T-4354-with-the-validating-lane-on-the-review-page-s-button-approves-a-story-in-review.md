---
id: T-4354
type: task
nature: remediation
title: With the validating lane on, the review page's button approves a story in review once the approval preview has no blockers, and says Approve
status: done
parent: S-1026
owner: alex
created: 2026-12-21T08:00:44Z
updated: 2026-12-21T08:33:43Z
transitions:
  - to: ready
    at: 2026-12-21T08:30:49Z
    by: agent-S-1026
  - to: in-progress
    at: 2026-12-21T08:30:49Z
    by: agent-S-1026
  - to: done
    at: 2026-12-21T08:33:43Z
    by: agent-S-1026
stream: S-1026
tags: [flaiover, dashboard, lane]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/issues.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md, flaiover/src/lib/issues.test.ts]
after: [T-4353]
usage:
  source: log
  seconds: 174
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4308
      output: 12359
      cache_read: 1753849
      cache_write: 129396
      cost: 1.6503
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 15
          cache_read: 64550
          cache_write: 22951
          cost: 0.0325
---
# T-4354 With the validating lane on, the review page's button approves a story in review once the approval preview has no blockers, and says Approve

## Work

The review page's Accept button (`flaiover/src/lib/components/Review.svelte`, `disabled={!canAccept}`) is held by `acceptHolds` (`flaiover/src/lib/review.ts`). One of its holds comes from the acceptance preview, which `loadPreview` reads from `GET /api/items/:id/acceptance`. While the validating lane is on, that preview used to fail for a story in review, so the button never enabled. T-4353 makes the preview answer the approval. This task makes the page act on that answer.

- With the lane on and the story in the lane's approve state (`lane` from `board.get`, and `laneStanding` in `review.ts` already knows both states), hold the button only on what holds an approval. These are the holds `acceptHolds` keeps for any story:
  - not writable;
  - a running acceptance;
  - the preview's blockers, which now name what the approval would refuse, such as the lane's pull being held;
  - uncommitted or unsaved files;
  - unticked criteria.
  Nothing about the suites or the cluster's deploy and checks holds it, since they run in the lane after the approval.
- Label the button Approve, and its running state to match, while the acceptance is an approval (the label is in `flaiover/src/lib/issues.ts`). Keep Accept for a story the lane lands, and for a project with no lane. The Not approved line already says that accepting here approves the story. Keep the label and that line in agreement.
- An approved story whose approval is already recorded keeps today's Approved standing. The button must not offer a second approval.
- Tests: in `flaiover/src/lib/review.test.ts`, `acceptHolds` for a review story with the lane on and an approval preview with no blockers returns no hold. With the lane's pull held, it returns the preview's blocker. In `flaiover/src/lib/components/Review.svelte.test.ts`, in the lane section, the button is enabled and reads Approve for an unapproved story in review, and clicking it posts the acceptance. A project with no lane still shows Accept.
- Update the review page's description in `docs/users/flaiover.md` (the validating lane and the review page's Approved and Not approved lines) and in `design/system/flaiover-dashboard.md`.

Waits for T-4353, whose preview answer this task reads. It uses the field T-4353 names in its Notes to tell an approval from a landing.

## Done when

- With the lane on, a story in review whose approval preview has no blockers has an enabled Approve button. Clicking it approves the story, and the page then shows it Approved and in line.
- With no lane, or for a story in the lane, the button is Accept and behaves as before.
- `pnpm` check, lint, and the tests of every file this task touches pass through `flai test`.

## Notes
