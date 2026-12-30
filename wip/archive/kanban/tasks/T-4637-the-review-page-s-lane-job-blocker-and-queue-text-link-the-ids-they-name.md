---
id: T-4637
type: task
nature: improvement
title: The review page's lane, job, blocker, and queue text link the IDs they name
status: done
parent: S-1082
owner: agent
created: 2026-12-29T22:00:05Z
updated: 2026-12-30T10:37:43Z
transitions:
  - to: ready
    at: 2026-12-30T10:26:32Z
    by: agent-S-1082
  - to: in-progress
    at: 2026-12-30T10:26:33Z
    by: agent-S-1082
  - to: done
    at: 2026-12-30T10:37:43Z
    by: agent-S-1082
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
usage:
  source: log
  seconds: 670
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1721
      output: 15194
      cache_read: 2392516
      cache_write: 181646
      cost: 2.2424
    - model: claude-sonnet-5-6
      input: 24
      output: 14498
      cache_read: 1154648
      cache_write: 150383
      cost: 0.6365
---
# T-4637 The review page's lane, job, blocker, and queue text link the IDs they name

## Work

Criteria 1, 2, 6, and 7 for these texts. It waits for nothing in this story; the story waits for S-1048's `IdLink` and S-1049's `LogText`.

- Draw each of flai's texts with `LogText` in `Review.svelte`:
  - The lane section: the passed-over reasons, the holds, and the exit reason.
  - The Rebase and resolve box: the answer, both error lines, the end reason, the round and the round reasons, and the error of a job that could not be read.
  - The blockers, the approval waits, the pull request's blockers, flai's line on a running verify (`verify_running_why`), and the preview's error.
  - A send-back's reason and blockers, and the merge queue's refusal with its reasons.
  - The reason no release is cut, and the sentence saying only the operator accepts.
- Leave the page's own words as they are. Those built in `lib/review.ts` stay text: the lane's approval, place, step, and room, what a rebase clears, `Waits on`, and the kluster's waiting line.
- Draw the thread links of a job's end, a lane hold, a lane exit, and a send-back with `IdLink` in place of the links built by hand. They lead where they did.

## Done when

- The page's test finds a link for a story in a blocker, in a lane hold, in a job's end reason, in a send-back's reason, and in a queue refusal, for a `TH-` ID in one of them, for an ID in each other text Work lists, and none where the text names no ID.
- The four thread links still open `/threads?thread=<id>`.
- Tests also cover a queue refusal with no reasons, a blocker that names a log path, which stays one log link, and the reviewed story's ID in the page's own sentences, which stays text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1082 changed Work and Done when on 2026-12-30, as approved on TH-1739.
