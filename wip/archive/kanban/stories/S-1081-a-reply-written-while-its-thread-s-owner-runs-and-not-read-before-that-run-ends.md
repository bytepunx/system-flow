---
id: S-1081
type: story
nature: remediation
title: A reply written while its thread's owner runs, and not read before that run ends, starts the owner again
status: done
parent: E-0045
owner: alex
created: 2026-12-29T21:59:48Z
updated: 2026-12-30T06:11:42Z
transitions:
  - to: ready
    at: 2026-12-30T04:26:07Z
    by: alex
  - to: in-progress
    at: 2026-12-30T04:26:16Z
    by: agent-S-1081
  - to: review
    at: 2026-12-30T05:57:58Z
    by: agent-S-1081
  - to: validate
    at: 2026-12-30T06:02:58Z
    by: flai
  - to: done
    at: 2026-12-30T06:11:42Z
    by: orchestrator
tags: [cli]
topics: [threads, strategic-agents, workflow, testing]
touches: [design/adrs/README.md, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/replan.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, docs/operators/settings.md, docs/operators/index.md, design/adrs/0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/inbox/look.go, flai/internal/inbox/look_test.go]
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
  seconds: 5509
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 1
      work: 90
  subagents:
    - type: verifier
      runs: 3
      calls: 32
      cost: 1.4519
      last: 2026-12-30T05:56:46Z
  models:
    - model: claude-opus-5-6
      input: 1925
      output: 60885
      cache_read: 17410096
      cache_write: 562038
      cost: 9.2019
    - model: claude-sonnet-5-6
      input: 72
      output: 37155
      cache_read: 2541988
      cache_write: 330398
      cost: 1.4519
  strategic:
    - kind: planner
      seconds: 320
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 34465
          cache_read: 3300630
          cache_write: 206957
          cost: 3.0052
    - kind: orchestrator
      seconds: 450
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 68
          output: 496
          cache_read: 2773926
          cache_write: 495954
          cost: 4.0999
        - model: claude-sonnet-5-6
          input: 28
          output: 100
          cache_read: 1220124
          cache_write: 161356
          cost: 0.7223
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: orchestrator
    at: 2026-12-30T00:14:26Z
  value: 37.5
  by: planner-S-1081
  at: 2026-12-30T00:15:01Z
forecast:
  duration: 1h56m
  delivery: 2026-12-30T19:35:00Z
  basis: "Its own forecast of 1h56m; 22nd in the pull order with an in-progress limit of 4, behind S-1014, S-1085, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054 and S-1055."
  by: flai
  at: 2026-12-30T04:16:12Z
finalized:
  by: alex
  at: 2026-12-30T04:26:04Z
evidence:
  - criterion: "When a reply on a thread a planner owns is written during a planner run on its item, and that run ends without having read it, `flai serve` starts the planner on the item once, with the trigger `reply TH-nnnn`, under the conditions of any other reply start: the `plan` action on, `orchestration.coalesce` passed, and the thread still open."
    commit: 6f82e03f25c5d642e866bf50c763f0ff2201fe95
    files: [flai/internal/serve/replan.go, flai/internal/serve/planner_triggers_test.go]
    test: TestAReplyWrittenDuringAPlannersRunStartsItWhenUnread, TestAReplyWhileAPlannerRunsStartsOneRunOnceThatRunEnds
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "When a reply on a thread on a story in progress is written during a run of the story's agent, and that run ends without having read it, `flai serve` starts the agent once, in that run's session, told the thread and who replied, spending no automatic restart."
    commit: a497c09090467f756ceb0da12dece9c11575b233
    files: [flai/internal/serve/agents_restart.go, flai/internal/harness/harness.go]
    test: TestAReplyItsAgentsRunEndedWithoutReadingStartsItOnce
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "A reply the run read before it ended starts nothing. A run has read a reply when its agent's last look at its inbox, by `inbox`, `wait_for_events`, or `task_done`, is later than the second the reply was written in, or was in that second and reported it. A run has not read a reply written after it ended. A look later than the run's end is not that run's, and the run then counts as having no look on record. With no look on record, or one that cannot be read, the reply counts as unread when it was written after the run started. One written in or before the second the run started counts as read, as today."
    commit: 736787f8c962a7bf8ef63328fc30bb29c24b8bba
    files: [flai/internal/serve/reply_read.go, flai/internal/inbox/look.go]
    test: TestARunHasReadAReplyByItsStartItsEndAndItsLastLook, TestLastLookTellsWhatTheAgentsNewestLookPassed
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "An ADR refining ADR-0407 §3 records what counts as read, and why the owner's last look is used rather than its run's start or its run's end."
    commit: b5176dede8eeaf8e320ce883ea90df6fba9a2b0c
    files: [design/adrs/0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md]
    test: the close-out's flai check and markdown lint at 02c5bea4c, and the verifier's review
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "Tests cover the success path and its failure paths, for a planner and for a story's agent: a reply written during the run and never read starts the owner once, and the next look starts nothing more; one read during the run starts nothing; one written in the second of the last look starts it only when that look did not report it; a missing and a damaged look record fall back to the run's start; a failed planner run still holds the reply back for `planRetry`, and starts the planner once that time has passed, though the failed run had looked at the reply; an agent the operator stopped, and a story blocked by hand, start nothing."
    commit: 736787f8c962a7bf8ef63328fc30bb29c24b8bba
    files: [flai/internal/serve/reply_read_test.go, flai/internal/inbox/look_test.go]
    test: the tests in reply_read_test.go, among them TestAFailedPlannerRunThatLookedHoldsTheReplyAndThenGivesItUp and TestAReplyWrittenDuringItsAgentsRunStartsNothing, passed in the close-out at 02c5bea4c
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "`design/system/strategic-agents.md`, `design/system/flai-cli.md`, `design/system/workflow.md`, and `docs/users/flai.md` say which replies start the owner, as the code now does."
    commit: 02c5bea4ce16e35f009fbbe068274ffddb94dfb5
    files: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md]
    test: the close-out's flai check and markdown lint at 02c5bea4c, and the verifier's review
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
  - criterion: "`docs/operators/settings.md` says `flai serve` sets `FLAI_REASONS` for a run of a role the project defines too, and `docs/operators/index.md` no longer says that an answer to a planner that ended asking does not start it again."
    commit: 01613f3947dc4c8cd7db76ba4d62728e9e4055c1
    files: [docs/operators/settings.md, docs/operators/index.md]
    test: the close-out's settings-index and markdown tiers at 02c5bea4c, and the verifier's review
    by: agent-S-1081
    at: 2026-12-30T05:57:51Z
---
# S-1081 A reply written while its thread's owner runs, and not read before that run ends, starts the owner again

## Goal

An answer always reaches the agent that owns its thread, even when it is written while that agent runs. Today `flai serve` starts a story's agent or a planner only for a reply written after its last run ended. A reply written during the run reaches the agent only if that run looks at its inbox again. When it ends without looking, nothing starts it, and the answer waits unread. This story starts the owner once more in that case, and only in that case.

## Acceptance criteria

- [x] When a reply on a thread a planner owns is written during a planner run on its item, and that run ends without having read it, `flai serve` starts the planner on the item once, with the trigger `reply TH-nnnn`, under the conditions of any other reply start: the `plan` action on, `orchestration.coalesce` passed, and the thread still open.
- [x] When a reply on a thread on a story in progress is written during a run of the story's agent, and that run ends without having read it, `flai serve` starts the agent once, in that run's session, told the thread and who replied, spending no automatic restart.
- [x] A reply the run read before it ended starts nothing. A run has read a reply when its agent's last look at its inbox, by `inbox`, `wait_for_events`, or `task_done`, is later than the second the reply was written in, or was in that second and reported it. A run has not read a reply written after it ended. A look later than the run's end is not that run's, and the run then counts as having no look on record. With no look on record, or one that cannot be read, the reply counts as unread when it was written after the run started. One written in or before the second the run started counts as read, as today.
- [x] An ADR refining ADR-0407 §3 records what counts as read, and why the owner's last look is used rather than its run's start or its run's end.
- [x] Tests cover the success path and its failure paths, for a planner and for a story's agent: a reply written during the run and never read starts the owner once, and the next look starts nothing more; one read during the run starts nothing; one written in the second of the last look starts it only when that look did not report it; a missing and a damaged look record fall back to the run's start; a failed planner run still holds the reply back for `planRetry`, and starts the planner once that time has passed, though the failed run had looked at the reply; an agent the operator stopped, and a story blocked by hand, start nothing.
- [x] `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `design/system/workflow.md`, and `docs/users/flai.md` say which replies start the owner, as the code now does.
- [x] `docs/operators/settings.md` says `flai serve` sets `FLAI_REASONS` for a run of a role the project defines too, and `docs/operators/index.md` no longer says that an answer to a planner that ended asking does not start it again.

## Tasks
- T-4645 An ADR refining ADR-0407 says when a run has read a reply on a thread it owns
- T-4646 The settings page and the operators guide say what S-1063 changed for FLAI_REASONS and for an answered planner
- T-4647 flai serve can tell whether an ended run had read a reply, from its agent's last look at the inbox
- T-4648 flai serve starts the planner for a reply written during its run that the run ended without reading
- T-4649 flai serve starts a story's agent for a reply written during its run that the run ended without reading
- T-4650 The designs and the user guide say a reply its owner's run ended without reading starts the owner again

## Notes

The orchestrator found the gap while it accepted S-1063, and asks on TH-1709 for this story. TH-1709 still awaits the operator. Its alternative is to leave the gap as designed and correct only the settings row. Finalize this draft only once TH-1709 is answered. If the answer is the alternative, only the last criterion and T-4646 are left.

E-0045's outcome 1 says that an answer always reaches the agent that owns its thread. No other story of the epic closes this gap.

### Planning

Planned by planner-E-0045 on 2026-12-29, against main and S-1067's branch. Revisited by planner-S-1081 on 2026-12-30, against main and S-1067's branch. The orchestrator approved the plan and its wording changes on TH-1738.

What the code does today:

- `replyStarts` (`flai/internal/serve/agents_restart.go`) passes over a reply written before the run's end, less a second. `planReplyAwaits` (`flai/internal/serve/replan.go`) takes a run that ended at or after the reply as its record.
- The orchestrator compares a reply with its run's start (`coveredBy`), and a project role queues each reply once (`awaitingRole` in `role_events.go`). Neither has the gap, and neither changes.
- Every look an agent takes at its inbox writes its cursor, `.flai-cache/mcp/<agent>.json`: `seen`, the time of the look, and `keys`, what it reported in that second. That says what a run read, so no extra run is spent on a reply it had read.
- The cursor is the agent's, not the run's: the next run's look replaces it. After a failed planner run, `planReplyAwaits` judges a reply by an older run, and a rule that knows only the run's start and the cursor would call the reply read because the failed run had looked. So the rule takes the run's end too (criteria 3 and 5, T-4645, T-4647, T-4648, T-4649).
- `TestAReplyWhileAPlannerRunsStartsNoSecondRun` asserts today's rule. T-4648 changes it.
- `design/system/strategic-agents.md` ("The run and how it ended") and `docs/users/flai.md` ("Running the planner") also say that an answer does not start a planner again. T-4650 corrects both.

Touches, where each came from. All were declared when planner-S-1081 checked them, and none was added:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/replan.go`, `agents_restart.go`, and their tests `planner_triggers_test.go`, `agents_restart_test.go` | Design (TH-1709) and layout. The two starts that miss the reply. |
| `flai/internal/inbox/inbox.go`, `inbox_test.go` | Layout. The cursor is private to that package. |
| `flai/internal/serve/reply_read.go`, `reply_read_test.go` | Layout. New files, for the rule both starts use. |
| `design/adrs/README.md` | Layout. T-4645's ADR; its own file has no name yet. |
| `design/system/strategic-agents.md`, `flai-cli.md`, `workflow.md`, `docs/users/flai.md` | Design. Each says today that a reply after the run's end starts the owner. |
| `docs/operators/settings.md` | Design (TH-1709). The `FLAI_REASONS` row. |
| `docs/operators/index.md` | Design. It says an answer does not start a planner again, which S-1063 changed. |

Not taken: the other paths `flai touches suggest` lists, such as `docs/users/flai-reference.md`, `template/CHANGELOG.md`, and `design/system/project-manifest.md`. The story adds no command, setting, or manifest key, and changes no convention.

No folder touch.

No `after`: S-1063, whose owner rule this story builds on, is done. S-1067 is in progress and changes `agents_restart.go`, `inbox.go`, and some of the same documents, but this story reads nothing it writes. A trial merge judges the overlap.

Layers: T-4645 and T-4646, then T-4647, then T-4648 and T-4649, then T-4650.

Figures:

- Forecast 1h56m, as `flai forecast` gives it at size 22, over 5 done stories. It was 2h3m over 4. It stands unadjusted: S-1069 (size 22) and S-1065 (size 24), done in this epic, took 1h52m and 1h46m of agent time, and the changes approved on TH-1738 add test cases but no file. Delivery is flai's date for it.
- Cost of delay: 37.50 USD a week, as `flai cod` works it out from the 15m of time lost per cycle the orchestrator set on TH-1738, at `planning.hour_rate` 150. It stands unadjusted. If TH-1709 is answered with the documents alone, the input needs another look.
- 2026-12-30T06:02:58Z: moved to validate: approved by orchestrator at 2026-12-30T06:01:43Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 02c5bea4ce16e35f009fbbe068274ffddb94dfb5
- Lane: S-1081-20261230T060259Z
- Enqueued verified: 02c5bea4ce16e35f009fbbe068274ffddb94dfb5
- At: 2026-12-30T06:11:42Z

Verdict: all 7 criteria are met at 02c5bea4ce16e35f009fbbe068274ffddb94dfb5, and nothing the verifier found holds the acceptance.

- 1: flai/internal/serve/replan.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/planner_triggers_test.go
- 2: flai/internal/serve/agents_restart.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/reply_read_test.go
- 3: flai/internal/serve/reply_read.go, flai/internal/inbox/look.go, flai/internal/serve/reply_read_test.go, flai/internal/inbox/look_test.go
- 4: design/adrs/0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md, design/adrs/README.md
- 5: flai/internal/serve/reply_read_test.go, flai/internal/inbox/look_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/agents_restart_test.go
- 6: design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md
- 7: docs/operators/settings.md, docs/operators/index.md
