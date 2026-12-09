---
id: S-0895
type: story
nature: remediation
title: A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed
status: done
owner: alex
created: 2026-12-09T00:05:59Z
updated: 2026-12-09T01:22:35Z
transitions:
  - to: ready
    at: 2026-12-09T00:13:42Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T00:13:49Z
    by: agent-S-0895
  - to: review
    at: 2026-12-09T01:21:11Z
    by: agent-S-0895
  - to: done
    at: 2026-12-09T01:22:35Z
    by: orchestrator
tags: []
topics: [agents, messages]
touches: [design/adrs/README.md, design/system/workflow.md, flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_test.go, docs/users/flai.md, design/adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md, design/issues/I-0452-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4053
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 6
      work: 39
  models:
    - model: claude-opus-5-5
      input: 240
      output: 64723
      cache_read: 14786224
      cache_write: 712998
      cost: 8.683
  strategic:
    - kind: planner
      seconds: 199
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 64
          output: 20016
          cache_read: 2563020
          cache_write: 112995
          cost: 1.8171
    - kind: orchestrator
      seconds: 164
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 45
          output: 392
          cache_read: 1545966
          cache_write: 238053
          cost: 0.5959
        - model: claude-sonnet-5-5
          input: 6
          output: 60
          cache_read: 43711
          cache_write: 31045
          cost: 0.0625
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h15m
    by: flai
    at: 2026-12-09T00:05:59Z
  value: 187.5
  by: planner-S-0895
  at: 2026-12-09T00:09:40Z
forecast:
  duration: 45m
  delivery: 2026-12-09T00:59:00Z
  basis: flai forecast's 32m (median 128 s per size unit over 101 done remediation stories, size 15), raised to 45m because the four tasks run in four sequential layers and the touches under flai/ select the integration tier at close-out
  by: planner-S-0895
  at: 2026-12-09T00:09:40Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:13:01Z
---
# S-0895 A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed

## Goal

This story remediates [I-0452](../../../design/issues/I-0452-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md), "A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0452 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0452 is closed with `flai issue close I-0452 --reason` saying what fixed it

## Tasks
- T-3794 Record the fix in an ADR and in workflow.md: a story's own notice awaits no reply, and an error exit with no question of its own is failed
- T-3795 A conversation whose newest entry is the story's own notice awaits no reply from the other story in AwaitingOther and wait_for_events
- T-3796 judgeIn records an error exit with no question of its own as failed, and a run asked on its own notice is answered and started again
- T-3797 Say in flai.md that a story's own notice keeps no agent waiting and an error exit restarts it, and close I-0452

## Notes

Cost of delay inputs set by flai from I-0452. time_lost_per_cycle 1h15m: 1h15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T22:59:31Z, 0 days before this story; under one cycle counts as one).

### Planning

The cause, read in the code. `judgeIn` in `flai/internal/serve/agents_launch.go` records a run `asked` whenever `messages.AwaitingOther` lists a conversation of its story, whatever the exit. `AwaitingOtherIn` in `flai/internal/messages/messages.go` reads `Conversation.Awaiting()`, which treats a `(notice)` entry like any other: a notice the story sent makes the conversation await the other story. The live-run judgement in `flai/internal/serve/agents_activity.go` and `awaitingReplies` in `flai/internal/mcpserver/server.go`, which answers `wait_for_events` with `end: true`, read it the same way. `answeredFrom` never starts such a run again, since `Awaiting()` stays the other story while no one replies.

The proposed fix, from I-0452's instance and its stated expectation. A conversation whose newest story entry is the story's own notice awaits no reply on that story's side: it makes no run asked, ends no `wait_for_events`, and `answeredFrom` counts it answered, so a run already stuck on one is started again. The recipient's side is unchanged: the notice still awaits its reply, as `work-management.md` asks. A run that ends on a non-zero exit with no question of its own open (`asking` and `askedAnswered` find none) is judged `failed`, whatever conversations are open, so the restart limit (ADR-0108) restarts it. An exit nobody saw keeps today's judgement.

Touches, by source:

| Touch | Source | Why |
|-------|--------|-----|
| `design/adrs/0347-…` | design | The decision refines ADR-0154 and ADR-0252. The number and slug are predicted; `task_done` widens the touches to the file written. |
| `design/adrs/README.md` | layout | The ADR index. |
| `design/system/workflow.md` | design | Its bullet "An answered agent" says when a run is `asked`. |
| `flai/internal/messages/messages.go`, `messages_test.go` | layout | `AwaitingOtherIn` and the notice mark. |
| `flai/internal/mcpserver/server.go`, `server_test.go` | layout | `awaitingReplies`, behind `wait_for_events`' `end`. |
| `flai/internal/serve/agents_launch.go`, `agents_activity.go`, `agents_test.go` | layout | `judgeIn`, `answeredFrom`, and the live-run judgement. |
| `docs/users/flai.md` | design | The paragraph on S-0335's wait for another story's reply. |
| `design/issues/I-0452-…`, `design/issues/summary.md` | goal | `flai issue close` writes them. |

`flai touches suggest` lists only weak co-changes, none above 22%: `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai-reference.md`, and others. None describes the judgement this story changes, so none is added. No folder touch is kept. No `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gives 32m (median 128 s per size unit over 101 done remediation stories, size 15). Raised to 45m: the four tasks run in four sequential layers, and the touches under `flai/` select the integration tier at close-out.

Cost of delay: `flai cod` gives 187.50 USD a week from the operator's input, 1h15m lost per 168h cycle at 150 USD an hour. It stands: one occurrence is all I-0452 records, and no input is changed.

### Accepted by the orchestrator

- Verified: 6f36cce5545f132dac4949942c7c5a1dc72cf121
- At: 2026-12-09T01:22:35Z

Verdict: accept; the close-out passed every step at 6f36cce5545f132dac4949942c7c5a1dc72cf121, and the diff meets both criteria.
- 1: flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md
- 2: design/issues/I-0452-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md, design/issues/summary.md
