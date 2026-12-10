---
id: T-3874
type: task
nature: improvement
title: The close-out and the move's verified rule need a suite verify's when names only for a story it matches
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:24Z
updated: 2026-12-09T22:26:22Z
transitions:
  - to: ready
    at: 2026-12-09T21:55:08Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:55:09Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T22:26:22Z
    by: agent-S-0917
stream: S-0917
tags: [flai]
touches: [flai/internal/verify/suites.go, flai/internal/verify/suites_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/cmd/verify_test.go, flai/internal/workitem/rules_test.go, flai/internal/hostapi/verify_suites.go, flai/internal/hostapi/verify_suites_test.go]
after: [T-3871]
usage:
  source: log
  seconds: 1873
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 298
      output: 35938
      cache_read: 4887530
      cache_write: 353258
      cost: 3.6246
---
# T-3874 The close-out and the move's verified rule need a suite verify's when names only for a story it matches

## Work

It waits for T-3871, whose method answers the suites a move needs for a story.

- `verify.NeededSuites` and `verify.StorySuites` take the story's claim and changed paths, and answer the suites the moves out of its state need under each transition's `when`. The close-out, `flai verify` (`verifyStory` in `flai/cmd/verify.go`, `StoryOptions` and `QueueTiersNotRunOf` in `flai/internal/verify/story.go`), runs those, and while the merge queue can batch records a suite `when` leaves out as `queued`, as it records a queue tier today, with why it was left. While the queue cannot batch, it runs every suite the `verify` names, as T-3867's ADR decides.
- The move's `verified` rule, in `flai/internal/workitem/rules.go`, counts `queued` as held already. Check that it judges a suite `when` left out that way, and change it only if it does not.
- The host API's `verifyNextMoves` and `verifyUnpassed`, in `flai/internal/hostapi/verify_suites.go`, answer the needed suites under `when`, so the review page shows what the close-out runs.
- Reproduce I-0429 in a test: a workflow whose move to review gives `when: {integration: ["flai/**"]}`, with an `integration` tier that gives no `queue`, while the merge queue can batch. A story that changes `flai/x.go` runs `integration` at its close-out, and its move to review needs it. A story that changes only `scripts/integration.sh` leaves it `queued`, and its move's `verified` passes.

## Done when

- The tests above pass in `suites_test.go`, `story_test.go`, `verify_test.go`, `rules_test.go`, and `verify_suites_test.go`.
- A workflow with no `when` selects and judges as before; the existing tests pass unchanged.
- `flai test` passes on the changed paths.

## Notes
