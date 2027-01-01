---
id: T-4870
type: task
nature: remediation
title: The no-owner recommendation test writes its recommendation in one step, and is shown to hold over 500 runs and to still catch a recommendation taken as an answer
status: backlog
parent: S-1132
owner: alex
created: 2027-01-01T00:34:48Z
updated: 2027-01-01T00:34:48Z
transitions: []
stream: S-1132
tags: [cli, tests]
touches: [flai/internal/ask/ask_test.go]
---
# T-4870 The no-owner recommendation test writes its recommendation in one step, and is shown to hold over 500 runs and to still catch a recommendation taken as an answer

## Work

`TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed` holds a write in the background, which reads the thread every 10 ms, and then calls the helper `recommend`. The helper writes a plain reply first and marks its heading `(recommendation)` in a second write. With no owner named, anyone's plain reply answers, so a read between the two writes takes the `allow` as the answer.

- See the test fail first. Run it with `-count=40`, or widen the gap with a short sleep between the helper's two writes, and write what you saw in the narrative. Take the sleep out again.
- In this test, write the recommendation with `threads.ReplyWith` and `threads.Marks{Recommendation: true}`, two minutes in, as `TestTheOwnersConfirmationAnswersAsTheRecommendationBegins` in the same file does. It accepts `allow`, and it puts the thread file in place with one rename.
- Leave `recommend` to its other callers. They need a recommendation that today's flai may refuse to write, or have no write held while it is written, or name an owner. Say in its doc comment that it writes in two steps, so it is not for a test that holds a write with no owner named.
- Change nothing in `flai/internal/ask/ask.go`. To check the test still catches the defect, take `|| e.Recommendation` out of `answerOn` for one run, see the test fail, and put it back.

It waits for no task.

## Done when

- The test's recommendation reaches the thread file in one write.
- From `flai/`, `go test ./internal/ask/ -run TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed -count=500` passes.
- From `flai/`, `go test -race ./internal/ask/` passes.
- The failure case is covered: with `answerOn` changed to take a recommendation as an answer, the test fails with `decided on a reply that is not an answer`. The change is not committed.
- The narrative records the failure seen before the fix, the two passing runs, and the failing run with `answerOn` changed.
- `flai test` passes on `flai/internal/ask/ask_test.go`.

## Notes
