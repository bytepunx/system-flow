---
id: S-1132
type: story
nature: remediation
title: TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed fails now and then, because its helper writes the recommendation in two steps and the held write reads the thread in between
status: done
owner: alex
created: 2027-01-01T00:32:32Z
updated: 2027-01-01T00:59:03Z
transitions:
  - to: ready
    at: 2027-01-01T00:36:20Z
    by: assistant-c-20270101T003058Z-3f4dbd
  - to: in-progress
    at: 2027-01-01T00:39:45Z
    by: agent-S-1132
  - to: review
    at: 2027-01-01T00:43:36Z
    by: system-flow
  - to: validate
    at: 2027-01-01T00:51:21Z
    by: flai
  - to: done
    at: 2027-01-01T00:59:03Z
    by: orchestrator
tags: [cli, tests]
topics: [testing]
touches: [flai/internal/ask/ask_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 237
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 2
      work: 11
  subagents:
    - type: verifier
      runs: 1
      calls: 4
      cost: 0.2249
      last: 2027-01-01T00:42:47Z
  models:
    - model: claude-opus-5-6
      input: 30
      output: 8265
      cache_read: 2777900
      cache_write: 264550
      cost: 2.8374
    - model: claude-sonnet-5-6
      input: 10
      output: 5063
      cache_read: 177228
      cache_write: 62600
      cost: 0.2249
  strategic:
    - kind: planner
      seconds: 281
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 64
          output: 20029
          cache_read: 7855315
          cache_write: 275007
          cost: 4.172
    - kind: orchestrator
      seconds: 172
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 25
          output: 192
          cache_read: 1053671
          cache_write: 189940
          cost: 1.5921
        - model: claude-sonnet-5-6
          input: 24
          output: 108
          cache_read: 851227
          cache_write: 118489
          cost: 0.5105
cost_of_delay:
  inputs:
    time_lost_per_cycle: 40m
    by: orchestrator
    at: 2027-01-01T00:37:31Z
  value: 100
  by: system-flow
  at: 2027-01-01T00:37:41Z
forecast:
  duration: 11m
  delivery: 2027-01-01T01:56:00Z
  basis: "Its own forecast of 11m; 2nd in the pull order with an in-progress limit of 2, behind S-1113 and S-1014."
  by: flai
  at: 2027-01-01T00:39:42Z
finalized:
  by: system-flow
  at: 2027-01-01T00:36:16Z
evidence:
  - criterion: "The recommendation in `TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed` reaches the thread file in one write, so a held write never reads it as a plain reply"
    commit: 06a30b8f817a49ef843ae44f06268502e6780755
    files: [flai/internal/ask/ask_test.go]
    test: "The test calls threads.ReplyWith with Marks{Recommendation: true}, which saves the thread once through atomicfile.WriteFile's rename"
    by: agent-S-1132
    at: 2027-01-01T00:42:36Z
  - criterion: "`go test ./internal/ask/ -run TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed -count=500` passes, and so does the package with `-race`"
    commit: 06a30b8f817a49ef843ae44f06268502e6780755
    files: [flai/internal/ask/ask_test.go]
    test: "go test ./internal/ask/ -run TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed -count=500 passed in 36 s, and go test -race ./internal/ask/ passed"
    by: agent-S-1132
    at: 2027-01-01T00:42:36Z
  - criterion: "The test still fails when `answerOn` in `flai/internal/ask/ask.go` is changed to take a recommendation as an answer, so it still holds what ADR-0420 decided"
    commit: 06a30b8f817a49ef843ae44f06268502e6780755
    files: [flai/internal/ask/ask_test.go]
    test: "With e.Recommendation taken out of answerOn by go test -overlay, the test failed: decided on a reply that is not an answer"
    by: agent-S-1132
    at: 2027-01-01T00:42:36Z
---
# S-1132 TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed fails now and then, because its helper writes the recommendation in two steps and the held write reads the thread in between

## Goal

`TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed` in `flai/internal/ask/ask_test.go` passes every time, so that it no longer fails the `flai` and `release flai` workflows on GitHub. It failed both for flai 1.136.47 on 2026-12-31, on Linux and on macOS, and the `flai` workflow for 1.136.46 before it.

The test is at fault, not `flai/internal/ask/ask.go`. The helper `recommend` writes the orchestrator's entry in two steps: a plain reply first, then a second write that marks the entry's heading `(recommendation)`. The test holds a write in the background, which reads the thread every 10 milliseconds. This test names no owner, so anyone's plain reply answers. When the held write reads the thread between the two steps, it takes the orchestrator's plain `allow` as the answer, lets the write through, and resolves the thread. The test then fails in one of two ways:

- `ask_test.go:492: no recommendation is pending`, as on GitHub: the thread was resolved before the helper read it again.
- `ask_test.go:493: decided on a reply that is not an answer: {allowed:true reason:}`, as on this host.

The other tests that call `recommend` name an owner, so the orchestrator's plain reply is no answer there and the gap does no harm.

On this host, `go test ./internal/ask/ -run TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed -count=40` failed 3 runs of 40, and 2 of 5 in an earlier run.

## Acceptance criteria

- [x] The recommendation in `TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed` reaches the thread file in one write, so a held write never reads it as a plain reply
- [x] `go test ./internal/ask/ -run TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed -count=500` passes, and so does the package with `-race`
- [x] The test still fails when `answerOn` in `flai/internal/ask/ask.go` is changed to take a recommendation as an answer, so it still holds what ADR-0420 decided

## Tasks
- T-4870 The no-owner recommendation test writes its recommendation in one step, and is shown to hold over 500 runs and to still catch a recommendation taken as an answer

## Notes

Found by the assistant on 2026-12-31 from the operator's report of the failed build of flai 1.136.47 (GitHub runs 53058593501 and 53058593753). The test came with S-1100, in commit 909aba622.

One way to fix it: this test's recommendation is the word `allow`, which `threads.ReplyWith` with `threads.Marks{Recommendation: true}` accepts and writes in one step. The helper `recommend` exists to write a recommendation as an older flai did, with no check of its first word, and the tests that need that name an owner. Another way is for the helper to build the marked file and put it in place with one rename.

Not in this story: `TestAWriteThroughALinkIsRefused` in `flai/internal/guard` fails on macOS in the same `flai` workflow runs. Its cause is another one and was not looked into here.

### Planning

The cause in the goal fits the code, which the planner read. The planner ran no test, as Go is not on its `PATH`, and read no GitHub run, as `gh` is not either.

The solution is the first of the two ways above: this one test writes its recommendation with `threads.ReplyWith`, which puts the thread file in place with one rename. `TestTheOwnersConfirmationAnswersAsTheRecommendationBegins`, in the same file, does so already while a write is held. The helper `recommend` stays for its other callers.

One of those callers names no owner either: the case "the timeout, no owner named" of `TestAConfirmationThatIsNoAnswerSetsTheThreadBackToOpen`. It holds no write while it writes the recommendation, so the gap does no harm there and it needs no change.

The touches:

| Touch | Source |
|-------|--------|
| `flai/internal/ask/ask_test.go` | Declared; holds the test and its helper |

No touch is a folder. `flai touches suggest` also lists `flai/internal/ask/ask.go`, `flai/internal/mcpserver/permission.go`, and `flai/internal/mcpserver/permission_test.go`. They are left out because no behaviour of flai changes: T-4870 changes `ask.go` for one run only, to see the test fail. No design or user document changes for the same reason.

One task, T-4870, holds the whole story. The fix is one call in one test, and the three criteria are checks of that same change.

- **Forecast, 11m:** flai's figure, unchanged. The delivery is flai's too, worked out again once the story was in ready. S-1112 and S-1110 each fixed a test that failed now and then, and took 12m and 22m of agent time over more files and three tasks each.
- **Cost of delay, 100 USD a week:** flai's figure from the input, unchanged: 40m lost per 168h cycle at 150 USD an hour. The orchestrator set the 40m the planner recommended on TH-1828, 20m for each of the two releases the test has failed.
- **No `after`:** the story reads no other open story's output. No other story in progress or in review touches the file.

D-0492 records how past stories ran `go test` by hand to reproduce such a failure, and how to use `go test -overlay` in place of editing a file for one run.
- 2027-01-01T00:51:21Z: moved to validate: approved by orchestrator at 2027-01-01T00:47:02Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: f27419de1752ddc92020bd60db82e893ab231111
- Lane: S-1132-20270101T005122Z
- Enqueued verified: 06a30b8f817a49ef843ae44f06268502e6780755
- At: 2027-01-01T00:59:03Z

Verdict: all three criteria are met at 06a30b8f817a49ef843ae44f06268502e6780755, where the close-out passed. The 500 runs and the -race run of criterion 2 are the story's recorded evidence; the verifier did not run them again.

- 1: flai/internal/ask/ask_test.go
- 2: flai/internal/ask/ask_test.go
- 3: flai/internal/ask/ask_test.go
