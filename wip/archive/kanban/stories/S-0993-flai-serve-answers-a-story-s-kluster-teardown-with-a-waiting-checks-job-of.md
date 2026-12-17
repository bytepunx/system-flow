---
id: S-0993
type: story
nature: remediation
title: flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down
status: done
owner: alex
created: 2026-12-17T08:26:36Z
updated: 2026-12-17T12:41:47Z
transitions:
  - to: ready
    at: 2026-12-17T08:33:41Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T11:43:37Z
    by: agent-S-0993
  - to: review
    at: 2026-12-17T12:40:12Z
    by: agent-S-0993
  - to: done
    at: 2026-12-17T12:41:47Z
    by: orchestrator
tags: [flai, serve, kluster]
topics: [kluster]
touches: [flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, design/system/kluster.md, docs/users/flai.md, design/issues/I-0481-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md, design/adrs/0389-a-kluster-request-of-a-story-s-agent-is-answered-with-a-waiting-job-only-when.md, design/adrs/README.md, design/system/flai-cli.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3405
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      work: 72
  subagents:
    - type: general-purpose
      runs: 2
      calls: 38
      cost: 1.1885
      last: 2026-12-17T11:54:40Z
  models:
    - model: claude-opus-5-5
      input: 242
      output: 62608
      cache_read: 23815445
      cache_write: 694100
      cost: 10.4335
  strategic:
    - kind: orchestrator
      seconds: 128
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 266
          cache_read: 1044173
          cache_write: 122598
          cost: 0.4209
        - model: claude-sonnet-5-5
          input: 4
          output: 44
          cache_read: 14006
          cache_write: 30305
          cost: 0.0373
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-17T08:26:36Z
  value: 37.5
  by: planner-S-0993
  at: 2026-12-17T08:31:57Z
forecast:
  duration: 1h
  delivery: 2026-12-17T13:21:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, behind S-0988 and S-0992."
  by: flai
  at: 2026-12-17T11:28:55Z
finalized:
  by: alex
  at: 2026-12-17T08:27:04Z
---
# S-0993 flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down

## Goal

This story remediates [I-0481](../../../design/issues/I-0481-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md), "flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0481 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0481 is closed with `flai issue close I-0481 --reason` saying what fixed it

## Tasks
- T-4160 An agent's kluster request in progress takes the place of a waiting look job, and a teardown is answered only with a teardown or a running job
- T-4163 A look queues no checks job while the story's deploy at that head runs or waits, and logs a look job it refuses unrun
- T-4168 kluster.md and the users guide say what a teardown request is answered with and that a look queues no checks behind its own deploy
- T-4172 Close I-0481 with the reason that names what fixed it

## Notes

Cost of delay inputs set by flai from I-0481. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T08:43:52Z, 1 day before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0481's instance and the code it names in `flai/internal/serve`:

1. `klusterPass.answerRequest` answers a teardown with a job of its story only when that job runs or is a waiting teardown. A request from the story's agent for a story in progress takes the place of a waiting job no agent asked for (T-4160).
2. `klusterPass.enqueue`, or `lookReview`, queues no checks job while a deploy of the same story at the same head runs or waits, whose checks run as its tail. `runIn` logs a look job it refuses unrun (T-4163).

Touches, all files:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/kluster_requests.go` | design: I-0481 names `answerRequest`'s one-job-per-story rule |
| `flai/internal/serve/kluster_requests_test.go` | layout: the tests of `answerRequest` |
| `flai/internal/serve/kluster.go` | design: I-0481 names `enqueue` and `runIn` |
| `flai/internal/serve/kluster_test.go` | layout: the tests of the looks and `enqueue` |
| `design/system/kluster.md` | design: § The requests and § Waiting and failures state the rule this changes |
| `docs/users/flai.md` | design: its kluster section's "One job per story" bullet; `documentation.md` asks for it in the same story |
| `design/issues/I-0481-…md` | criteria: criterion 2 closes it |

`flai touches suggest` listed nothing: the story declared no touches. No folder touch is kept. An ADR, if T-4168 judges one is needed, is added by `flai adr new`, and `flai task done` widens the touches.

Forecast: `flai forecast` gave 25m at size 9. Raised to 1h, delivery moved by the same 35m. The serve-package tests need a queued look job and a running deploy set up, and the close-out runs the integration tier for a change under `flai/`, about 15m on S-0979.

Cost of delay: 37.50 USD a week from flai's input `time_lost_per_cycle` 15m at 150 USD an hour, as `flai cod` gave it. It stands: I-0481 has one instance, and a teardown done by hand costs about what the input says.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: afa8b6e910a562ba0e6e6dd29e0834753a87df1d
- At: 2026-12-17T12:41:47Z

Verdict: S-0993 meets both acceptance criteria at afa8b6e with a clean close-out and the design, ADR and user docs updated.
- 1: flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go
- 2: design/issues/I-0481-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md, design/issues/summary.md
