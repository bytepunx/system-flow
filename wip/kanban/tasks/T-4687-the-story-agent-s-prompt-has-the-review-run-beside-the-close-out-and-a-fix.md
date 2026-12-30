---
id: T-4687
type: task
nature: improvement
title: The story agent's prompt has the review run beside the close-out and a fix reviewed on its own, with and without a verifier
status: done
parent: S-1090
owner: alex
created: 2026-12-30T07:50:14Z
updated: 2026-12-30T08:57:05Z
transitions:
  - to: ready
    at: 2026-12-30T08:44:57Z
    by: agent-S-1090
  - to: in-progress
    at: 2026-12-30T08:44:58Z
    by: agent-S-1090
  - to: done
    at: 2026-12-30T08:57:05Z
    by: agent-S-1090
stream: S-1090
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4684]
usage:
  source: log
  seconds: 727
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 248
      output: 12105
      cache_read: 829812
      cache_write: 96527
      cost: 1.0694
---
# T-4687 The story agent's prompt has the review run beside the close-out and a fix reviewed on its own, with and without a verifier

## Work

It waits for T-4685, since the prompt says in the conventions' words what they say.

In `flai/internal/harness/harness.go`:

- `delegation` ends its paragraph on the close-out with the whole text of `review`, after "The passing run … is the story's run before review". Put the hand-off to the verifier between the request for the close-out and the wait for `verified`, so that the prompt reads in the order the agent works.
- `review` has three cases:
  - **With a verifier:** commit, ask for the close-out, then launch one fresh verifier in the foreground with the commit and each criterion. Then hold `wait_for_events` for `verified`, edit nothing in the worktree until it, and fix what both found in one commit. Then the close-out again and the review of the fix, as the ADR bounds it. Before the move: a close-out passed at the head, and every criterion found met by a review that covers it, ticked with the files that review named.
  - **With the verifier off, or no sub-agents:** the agent reviews the diff itself while the close-out runs, and a fix's diff after it, in the same order.
  - **A formula's instance:** no review, as today, and the close-out alone.
- Say what happens where flai serve does not run, as the ADR has it.
- `rules` says to tick each criterion again after the passing close-out. That stands; check that it does not contradict the new order.
- Bring the comments of `delegation`, `review`, and `verifierOff` in step, citing the new ADR beside ADR-0405.

Keep the resumed prompts as they are: a resumed session keeps its first prompt and is not told the workflow again (D-0810).

If S-0998 has landed, the prompt's text is in the baseline story role file and its tests are the golden prompts. Change it there, and widen this task's touches.

## Done when

- `harness_test.go` proves, over `storyStarts`, on the host and in a container, that the prompt asks for the close-out, then the verifier, then the wait for `verified`, in that order. `TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview` requires the opposite order today, and changes with it.
- It proves that the prompt says the commit the verifier is given, no edit while the close-out runs, one commit for both sets of findings, the review of a fix with its bound, and what the move to review needs.
- The other cases are covered too:
  - with the verifier off, the agent reviews the diff itself in the same order, and is handed no verifier;
  - with the explorer alone off, it is still asked for the verifier's review;
  - a formula's instance is asked for no review;
  - a close-out that stops, one that stops with nothing to fix in the branch, and no flai serve running each have their words;
  - a resumed session is not told the workflow again.
- No prompt still says "at the head the close-out passed at" of the first review, or asks for a whole review after every fix.
- `flai test flai/internal/harness/harness.go flai/internal/harness/harness_test.go` passes.

## Notes
