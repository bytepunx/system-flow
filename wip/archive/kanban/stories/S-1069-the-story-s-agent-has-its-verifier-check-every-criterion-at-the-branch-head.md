---
id: S-1069
type: story
nature: remediation
title: The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part
status: done
parent: E-0045
owner: alex
created: 2026-12-28T20:01:06Z
updated: 2026-12-29T08:05:20Z
transitions:
  - to: ready
    at: 2026-12-29T00:53:49Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T02:14:32Z
    by: agent-S-1069
  - to: review
    at: 2026-12-29T07:17:03Z
    by: agent-S-1069
  - to: validate
    at: 2026-12-29T07:43:34Z
    by: flai
  - to: done
    at: 2026-12-29T08:05:20Z
    by: alex
blocked:
  - from: 2026-12-29T03:10:48Z
    until: 2026-12-29T06:21:30Z
    reason: awaiting the operator on TH-1692
tags: [cli, conventions]
topics: [acceptance, workflow, testing]
touches: [design/adrs/README.md, design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/.claude/agents/verifier.md, ".claude/agents/verifier.md", template/CHANGELOG.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/criteria_test.go, design/system/workflow.md, design/system/agent-context.md, docs/users/flaiover.md, docs/users/flai.md, design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md, design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md, design/system/workflow-agents.md]
after: [S-1064]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6708
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 5
      work: 139
  subagents:
    - type: general-purpose
      runs: 4
      calls: 74
      cost: 3.6767
      last: 2026-12-29T02:29:18Z
    - type: verifier
      runs: 2
      calls: 15
      cost: 0.8895
      last: 2026-12-29T07:15:38Z
  models:
    - model: claude-opus-5-5
      input: 3969
      output: 117415
      cache_read: 27483343
      cache_write: 1509827
      cost: 17.7849
    - model: claude-sonnet-5-6
      input: 34
      output: 15394
      cache_read: 1115692
      cache_write: 249556
      cost: 0.8895
  strategic:
    - kind: orchestrator
      seconds: 428
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 97
          output: 577
          cache_read: 4330626
          cache_write: 530476
          cost: 5.6796
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: orchestrator
    at: 2026-12-28T20:03:12Z
  value: 37.5
  by: system-flow
  at: 2026-12-28T20:03:57Z
forecast:
  duration: 42m
  delivery: 2026-12-29T02:01:00Z
  basis: "Its own forecast of 42m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057, S-1076 and S-1065."
  by: flai
  at: 2026-12-29T01:13:47Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:05:02Z
evidence:
  - criterion: "Before the move to review, the story's agent has its verifier sub-agent review the diff `main...story/S-nnnn` at the head against each criterion, as the orchestrator's verifier does, naming for each the files that meet it or what is missing. It unticks each criterion the review finds unmet, then fixes it or asks for a waiver. `design/conventions/work-management.md` and `delegation.md`, and their template copies, say so."
    commit: 6efaef76f8f3f38ff154c80164c3096ad72e1b40
    files: [design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, template/root/design/conventions/delegation.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md, flai/internal/harness/harness.go]
    test: "close-out S-1069-20261229T065932Z passed at 6efaef76f8f3f38ff154c80164c3096ad72e1b40; verifier review at the head found criterion 1 met (work-management.md:36, delegation.md:25,44,46, template copies identical)"
    by: agent-S-1069
    at: 2026-12-29T07:16:47Z
  - criterion: "`work-management.md` and its template copy say that a criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part."
    commit: 6efaef76f8f3f38ff154c80164c3096ad72e1b40
    files: [design/conventions/work-management.md, template/root/design/conventions/work-management.md]
    test: "verifier review at the head: work-management.md:54 and its template copy say a part is never ticked, waiver via thread_open operator_only, an issue does not meet the part; close-out passed"
    by: agent-S-1069
    at: 2026-12-29T07:16:48Z
  - criterion: "Tests cover the success path and its failure paths: the prompt of every story agent, on the host and in a container, asks for the verifier's review before the move to review; a criterion the verifier review finds unmet is unticked, which drops its evidence, and the move to review is refused until it is met or waived."
    commit: 6efaef76f8f3f38ff154c80164c3096ad72e1b40
    files: [flai/internal/harness/harness_test.go, flai/internal/mcpserver/criteria_test.go]
    test: TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview (host and container), TestNoPromptMakesTheReviewDependOnTheDiffsSize, TestAnAgentWithNoVerifierChecksEachCriterionItself, TestAFormulasInstanceIsNotAskedForTheReview, TestThePromptNeverTicksACriterionMetOnlyInPart, TestAnUnmetCriterionIsUntickedAndHoldsTheMoveToReview pass in the close-out at 6efaef76f8f3f38ff154c80164c3096ad72e1b40
    by: agent-S-1069
    at: 2026-12-29T07:16:50Z
---
# S-1069 The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part

## Goal

A second reader checks a story's criteria against its diff before the story reaches review, every time. Today the story's agent checks its own work, and starts a verifier only when the diff is too large to read itself (ADR-0110). S-1032's and S-1033's agents each ticked a criterion that was not met, S-1033's although it had filed I-0531 for the part that was missing. The orchestrator's verifier found both only in review (TH-1623, TH-1624), and both stories were accepted with the gaps.

## Acceptance criteria

- [x] Before the move to review, the story's agent has its verifier sub-agent review the diff `main...story/S-nnnn` at the head against each criterion, as the orchestrator's verifier does, naming for each the files that meet it or what is missing. It unticks each criterion the review finds unmet, then fixes it or asks for a waiver. `design/conventions/work-management.md` and `delegation.md`, and their template copies, say so.
- [x] `work-management.md` and its template copy say that a criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part.
- [x] Tests cover the success path and its failure paths: the prompt of every story agent, on the host and in a container, asks for the verifier's review before the move to review; a criterion the verifier review finds unmet is unticked, which drops its evidence, and the move to review is refused until it is met or waived.

## Tasks
- T-4565 An ADR has a verifier review the diff against each criterion before every move to review, amending ADR-0110
- T-4566 The conventions and the verifier's definition have each criterion reviewed at the head before every move to review, and a part never ticked
- T-4567 The story agent's prompt asks for the verifier's review of every criterion before the move to review, and a test holds what follows an unmet one
- T-4568 The workflow and sub-agent designs and the user guides say the verifier reviews every story before it goes to review

## Notes

Split from S-1064 on 2026-12-28, as TH-1636 confirmed and TH-1666 approved. Its criteria 2 and 4, and part of its criterion 5, are here. Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 4): agents must never tick criteria that have not been met. See E-0045's Notes.

### Planning

Planned by planner-S-1064 on 2026-12-28.

Weighing the verifier before every move: S-1032 and S-1033 were two of the 21 stories through the lane since 2026-12-18, and each cost a story of rework. A verifier run reads the diff and the criteria, not the suite, so it costs far less than a story. TH-1636 confirmed the trade, with an ADR that amends ADR-0110 (T-4565).

What says today that the review is optional: `delegation` in `flai/internal/harness/harness.go`, two bullets of `delegation.md`, the verifier's definition, one paragraph of `agent-context.md`, and two user guides.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/conventions/work-management.md`, `design/conventions/delegation.md` | Declared on S-1064 before the split. |
| `template/root/design/conventions/work-management.md`, `delegation.md`, `template/root/.claude/agents/verifier.md`, `.claude/agents/verifier.md`, `template/CHANGELOG.md` | Co-change and design. The template's copies, and the verifier's definition (T-4566). |
| `design/adrs/README.md` | Design. The ADR's index, which flai generates. The ADR's own file has no name yet (T-4565). |
| `flai/internal/harness/harness.go`, `harness_test.go` | Layout. The prompt (T-4567). |
| `flai/internal/mcpserver/criteria_test.go` | Layout. What follows an unmet criterion, with the agent's own tools (T-4567). |
| `design/system/workflow.md`, `design/system/agent-context.md`, `docs/users/flai.md`, `docs/users/flaiover.md` | Layout, by a search for the verifier. Each says when it reviews (T-4568). |

Not taken: the other paths `flai touches suggest` lists, such as `design/system/flai-cli.md` and `docs/operators/index.md`. The story adds no command and no setting.

No folder touch. S-1062, S-1065, and S-1067 also change `work-management.md`, so write each change as a bullet or sentence of its own. S-0998 moves the prompt's text out of `harness.go`; T-4567 says what to do when it has landed.

`after`:

- S-1064: this story reads the evidence that S-1064 has `criteria_tick` take. The files the verifier names for each criterion are what the agent gives there, and criterion 3's test drops that evidence.

Figures:

- Forecast 42m, as `flai forecast` gives it at size 18 (3 criteria, 15 touches). It stands unadjusted: the work is prose in one ADR, two conventions, and one prompt, with few tests.
- Cost of delay: 37.50 USD a week, as `flai cod` works it out from the 15m of time lost per cycle set on TH-1667, at `planning.hour_rate` 150. It stands unadjusted. It is half of the 30m that TH-1664 set for S-1064 before the split.
- 2026-12-29T07:43:34Z: moved to validate: approved by alex at 2026-12-29T07:42:38Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
