---
id: S-1061
type: story
nature: improvement
title: The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:01:52Z
updated: 2026-12-29T01:13:36Z
transitions:
  - to: ready
    at: 2026-12-28T19:41:04Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-28T19:41:12Z
    by: agent-S-1061
  - to: review
    at: 2026-12-28T21:46:11Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T23:36:37Z
    by: alex
  - to: review
    at: 2026-12-29T01:07:49Z
    by: agent-S-1061
  - to: validate
    at: 2026-12-29T01:11:01Z
    by: flai
  - to: done
    at: 2026-12-29T01:13:36Z
    by: orchestrator
tags: [cli, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/serve/agents_restart.go, flai/internal/threads, design/system/workflow.md, design/system/flai-cli.md, design/conventions/strategic-agents.md, docs/operators/index.md, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, docs/users/flai.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12992
  priced_by: harness
  turns:
    - day: 2026-12-28
      ceremony: 5
      work: 88
    - day: 2026-12-29
      ceremony: 2
      work: 101
  subagents:
    - type: general-purpose
      runs: 8
      calls: 205
      cost: 9.5811
      last: 2026-12-28T23:37:52Z
  models:
    - model: claude-opus-5-5
      input: 2669
      output: 220953
      cache_read: 54320171
      cache_write: 2436399
      cost: 29.4349
  strategic:
    - kind: planner
      seconds: 221
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 24919
          cache_read: 2804715
          cache_write: 203499
          cost: 2.6875
    - kind: orchestrator
      seconds: 514
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 63
          cache_read: 317757
          cache_write: 30045
          cost: 0.1322
        - model: claude-opus-5-6
          input: 64
          output: 452
          cache_read: 2738165
          cache_write: 434283
          cost: 3.5248
        - model: claude-sonnet-5-6
          input: 34
          output: 201
          cache_read: 1262167
          cache_write: 244286
          cost: 0.7738
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: orchestrator
    at: 2026-12-28T19:38:39Z
  value: 150
  by: planner-S-1061
  at: 2026-12-28T19:38:53Z
forecast:
  duration: 1h
  delivery: 2026-12-28T21:04:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1046 and S-1057."
  by: flai
  at: 2026-12-28T19:41:10Z
finalized:
  by: orchestrator
  at: 2026-12-28T19:40:29Z
---
# S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread

## Goal

When the operator replies on an open thread on a story in review or in the validating lane, or on one of its tasks, flai sends the story back to in-progress, naming the thread, and flai serve starts the story's agent on it. A finding such as "criterion 5 not met" is then worked by the agent that can fix it, rather than left in review for the operator to settle by hand.

## Acceptance criteria

- [x] The operator's reply on an open thread on a story in `review` or `validate`, or on one of its tasks, moves the story to `in-progress` with a send-back whose reason names the thread and quotes the reply's first line.
- [x] flai serve then starts the story's agent once for that send-back, in its last run's session, told the thread, as `startSentBack` (`flai/internal/serve/agents_restart.go`) does for a failing required check (ADR-0167), or in a new session told to take the story up when its last run has none. It spends no automatic restart.
- [x] Resolving the thread with no reply, waiving a criterion (`flai criteria waive`), and accepting the story send nothing back. A reply on a thread on a story in another state moves nothing.
- [x] The agent started on the thread works what it asks, replies on the thread with what it changed and the commit, and moves the story to review again. `design/conventions/strategic-agents.md` (and its template copy) has the orchestrator resolve its finding's thread once the finding is gone at the new head, and words a "not met" thread so that it names what the agent is to do.
- [x] Tests cover the success path and its failure paths: a reply on a story in review sends it back and starts its agent; a reply on a story in validate does the same; a resolve alone, a waiver, and a reply on a story in progress send nothing back; a story whose send-back is refused, such as a blocked story, leaves the thread open and says why on it; an agent whose last run has no session gets a new one; the agent host action being off starts nothing and logs it.
- [x] `design/system/workflow.md`, `design/system/flai-cli.md`, and the operators guide (`docs/operators/index.md`) say that the operator's reply on a review thread sends the story back to its agent.

## Tasks
- T-4511 The threads package finds the operator's reply on a thread since a story entered its state, apart from a resolve
- T-4512 The orchestrator's not-met thread names what the agent is to do, and the orchestrator resolves it once the finding is gone at the new head
- T-4513 flai serve sends a story in review or validate back to in-progress on the operator's reply on a thread on it
- T-4514 flai serve starts the story's agent once on a thread send-back, in its last session or a new one, spending no automatic restart
- T-4515 The workflow design, the CLI design, and the operators guide say the operator's reply on a review thread sends the story back to its agent
- T-4553 The flai and flaiover user guides say the operator's reply on a review thread sends the story back, and a resolve or a waiver does not
- T-4583 A reply in the validating lane starts the agent through look, look alone logs the agent being off, and a held reply survives the move from review into the lane
- T-4584 The guides say a thread the operator opens on a waiting story sends it back, and that the reply counts from when the story came to wait

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 1). See E-0045's Notes for the analysis.

S-1032 (TH-1623) and S-1033 (TH-1624) each sat in review with an orchestrator finding that a criterion was not met. Their agents' sessions had ended at the move to review, nothing started them again, and the operator accepted both with the gaps in place.

S-1063 (the wake on any reply) covers threads on stories in other states and threads other agents own. This story is the review case, which also needs the send-back.

Open for planning: whether a reply that only acknowledges, with no request, should still send the story back. The operator's words were that review threads the operator responds to send the story back, so the criteria say every reply does.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1061 on 2026-12-28 against the code on main.

What the code does today:

- `resume` (`flai/internal/serve/agents_restart.go`) starts a run again only when it ended `asked`. A run that moved its story to review is judged `worked` (`judgeIn`, `agents_launch.go`), so nothing wakes it.
- `startSentBack` and its helpers start an agent after a forge, queue, accept, or kluster send-back. `look` (`agents_launch.go`) calls them only while the `agent` host action is on.
- `harness.SentBack` (`flai/internal/harness/harness.go`) words what the started agent is told. No field of it fits an operator's reply: `ByHand` says the story was sent back "by hand", and that flai serve resolves the thread.
- `sentBackSaid` (`flai/internal/serve/agents_start.go`) words the same in the serve journal and the started event.
- `threads.Resolve` appends a "Resolved:" entry, so a resolve looks like a reply unless the helper tells them apart (criterion 3). `threads.OperatorName` says which authors are the operator.
- The transitions back from `review` and `validate` carry the rule `not-blocked` (`design/workflows/board.md`), so a blocked story's send-back is refused, as criterion 5 expects.

For the story's agent, where the tasks leave room:

- T-4513's pass runs before the `cfg.Enabled` branch of `look`, beside `resolveAcceptSentBack`. Criterion 1 sends the story back whether or not the `agent` host action is on. Only the agent's start (T-4514) waits for the action.
- T-4513 tries a refused send-back again at each look, and writes the refusal on the thread once per reply. The story then goes back once its block is lifted.
- T-4514 finds the thread from the move's reason, so `sendback.go` holds the reader of that reason beside its builder. The replied-to thread need not have the `Acceptance sent back:` title that `startAcceptSentBack` looks for.
- The agent is told to reply on the thread with the change and the commit, and that flai serve does not resolve it.
- The reason quotes one line of the reply. `sendBackCause` (`flai/internal/metrics/rework.go`) looks for words such as `required check` anywhere in a reason, so a quote that holds them is counted under that cause. Otherwise the send-back counts as `hand`, which ADR-0396 §4 gives an operator's move. A cause of its own would need an ADR, and is left out.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/agents_restart.go`, `design/system/workflow.md`, `design/system/flai-cli.md`, `design/conventions/strategic-agents.md`, `docs/operators/index.md` | Declared. |
| `flai/internal/threads` | Declared, a folder. Kept because the story declared it. Its tasks name `threads.go` and `threads_test.go`, which replace it in the story's claim (ADR-0096). |
| `flai/internal/threads/threads.go`, `threads_test.go` | Layout. They hold the helper that finds the operator's reply since the story entered its state, telling a resolve apart. |
| `flai/internal/serve/thread_sendback.go`, `thread_sendback_test.go` | Layout, new. The pass that sends the story back. |
| `flai/internal/serve/agents_launch.go` | Layout. `look` calls the new pass. |
| `flai/internal/serve/agents_restart_test.go` | Layout. The agent's start is tested here. |
| `flai/internal/serve/agents_start.go`, `flai/internal/harness/harness.go`, `harness_test.go` | Co-change, added on 2026-12-28. S-0823's send back by hand changed them for the same purpose: what the agent, the journal, and the event are told. T-4514 changes them. |
| `flai/internal/sendback/sendback.go`, `sendback_test.go` | Layout. The send-back's reason names the thread and quotes the reply. |
| `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md` | Co-change. Each convention change lands in the template in the same story, with a changelog line. |
| `docs/users/flai.md`, `docs/users/flaiover.md` | Co-change, added on 2026-12-28. Both describe the send back by hand. T-4553 changes them. |

Dropped on 2026-12-28: the declared `template/design/conventions/strategic-agents.md`, which does not exist. The answer on TH-1636 (proposal 3) confirmed it.

Not taken:

- `flai/internal/serve/agents_activity.go`. S-1063 widens `answered` there for every owner, and this story needs only the review case.
- `design/workflows/roles/orchestrator.md`. It tells the orchestrator to follow the convention's section, which T-4512 changes.
- The other paths `flai touches suggest` lists, such as `docs/users/flai-reference.md` and `design/adrs/README.md`. The story adds no command or setting, and the plan expects no ADR.

No folder touch beyond the declared one. Write the convention change as a bullet of its own under § Accepting a story, since S-1062 and S-1067 also change `strategic-agents.md`.

`after`: none. S-1063 builds on this story's send-back for a story in review or validate.

Figures:

- Forecast 1h, kept. `flai forecast` now says 55m at size 27 (6 criteria, 21 touches), close to the plan's figure. The remaining 5m is for the failure paths to test. Delivery is flai's date for 55m, plus those 5m.
- Cost of delay: 150 USD a week, as `flai cod` works it out from the 1h of time lost per cycle set on TH-1657, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-28T23:36:37Z: moved to in-progress: Fix the identified issues raised in thread 1674
- 2026-12-29T01:11:01Z: moved to validate: approved by orchestrator at 2026-12-29T01:09:50Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a5146d4ebc57384ab8a4ed70df06a153bb94aa2f
- Lane: S-1061-20261229T011102Z
- Enqueued verified: 180bf858b546e7a4864dc9c27d43c14cdf9bd64a
- At: 2026-12-29T01:13:36Z

Verdict: all six criteria are met at 180bf858b546e7a4864dc9c27d43c14cdf9bd64a, the four points of TH-1674 are settled, and no finding blocks acceptance.

- 1: flai/internal/serve/thread_sendback.go, flai/internal/serve/agents_launch.go, flai/internal/sendback/sendback.go, flai/internal/threads/threads.go
- 2: flai/internal/serve/agents_restart.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_launch.go, flai/internal/harness/harness.go
- 3: flai/internal/threads/threads.go, flai/internal/serve/thread_sendback.go
- 4: flai/internal/harness/harness.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md
- 5: flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/threads/threads_test.go, flai/internal/sendback/sendback_test.go, flai/internal/harness/harness_test.go
- 6: design/system/workflow.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md
