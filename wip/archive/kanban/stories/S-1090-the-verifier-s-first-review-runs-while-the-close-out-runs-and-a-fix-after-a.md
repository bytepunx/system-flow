---
id: S-1090
type: story
nature: improvement
title: The verifier's first review runs while the close-out runs, and a fix after a review costs one close-out and a review of the fix
status: done
owner: alex
created: 2026-12-30T07:45:37Z
updated: 2026-12-30T10:03:32Z
transitions:
  - to: ready
    at: 2026-12-30T07:57:13Z
    by: assistant-c-20261230T054038Z-e3d5b3
  - to: in-progress
    at: 2026-12-30T08:27:05Z
    by: agent-S-1090
  - to: review
    at: 2026-12-30T09:48:23Z
    by: agent-S-1090
  - to: validate
    at: 2026-12-30T09:52:46Z
    by: flai
  - to: done
    at: 2026-12-30T10:03:32Z
    by: alex
blocked:
  - from: 2026-12-30T08:27:06Z
    until: 2026-12-30T08:40:47Z
    reason: awaiting the operator on TH-1757
  - from: 2026-12-30T08:51:36Z
    until: 2026-12-30T09:37:50Z
    reason: awaiting the operator on TH-1764
  - from: 2026-12-30T09:37:50Z
    until: 2026-12-30T09:37:59Z
    reason: awaiting the operator on TH-1765
  - from: 2026-12-30T09:39:14Z
    until: 2026-12-30T09:40:08Z
    reason: awaiting the operator on TH-1766
tags: [cli, conventions, template]
topics: [delegation, acceptance, workflow, testing]
touches: [design/adrs/README.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md, template/CHANGELOG.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/workflow.md, design/system/agent-context.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md, docs/users/flaiover.md, design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md, design/system/conventions.md, docs/operators/index.md, design/issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md, design/issues/summary.md]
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
  seconds: 1948
  priced_by: harness
  turns:
    - day: 2026-12-30
      hand_edits: 2
      work: 42
  subagents:
    - type: general-purpose
      runs: 3
      calls: 24
      cost: 1.5879
      last: 2026-12-30T08:45:31Z
    - type: verifier
      runs: 3
      calls: 27
      cost: 1.1746
      last: 2026-12-30T09:47:05Z
  models:
    - model: claude-opus-5-6
      input: 1893
      output: 112129
      cache_read: 9471964
      cache_write: 795529
      cost: 9.6745
    - model: claude-sonnet-5-6
      input: 60
      output: 27414
      cache_read: 2171387
      cache_write: 273298
      cost: 1.1746
  strategic:
    - kind: planner
      seconds: 543
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 120
          output: 42352
          cache_read: 17436892
          cache_write: 667963
          cost: 10.2814
    - kind: orchestrator
      seconds: 654
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 89
          output: 555
          cache_read: 3067277
          cache_write: 603106
          cost: 4.5781
        - model: claude-sonnet-5-6
          input: 31
          output: 188
          cache_read: 1113344
          cache_write: 170236
          cost: 0.6792
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: orchestrator
    at: 2026-12-30T07:50:53Z
  value: 150
  by: planner-S-1090
  at: 2026-12-30T07:52:17Z
forecast:
  duration: 1h45m
  delivery: 2026-12-30T11:56:00Z
  basis: "Its own forecast of 1h45m; 1st in the pull order with an in-progress limit of 4, behind S-1049, S-1086 and S-1089."
  by: flai
  at: 2026-12-30T08:26:56Z
finalized:
  by: system-flow
  at: 2026-12-30T07:45:57Z
evidence:
  - criterion: "The conventions and the story agent's prompt have the agent hand the diff `main...story/S-nnnn` and each criterion to a verifier when it asks flai serve for the first close-out, and take up the review's findings and the close-out's verdict together, so that one commit carries the fixes for both"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [flai/internal/harness/harness.go, design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/design/conventions/work-management.md]
    test: "TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview; found met by verifier 1"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: "After a fix, the agent hands a verifier the diff from the reviewed head to the new head, the criteria the review before it found unmet, its other findings, and each criterion it found met whose named files the fix changed (TH-1757); the verifier answers for each whether it is now met, and names anything the fix itself broke. No whole review of `main...story/S-nnnn` runs again unless the fix changed files outside what the findings named"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [flai/internal/harness/harness.go, design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/design/conventions/work-management.md, design/system/workflow.md, design/system/agent-context.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md]
    test: "TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview; found met by verifier 1"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: "Before the move to review, a close-out has passed at the branch's head, and every criterion has been found met by a review, the first or one of a fix, that covers the changes up to that head: a criterion is ticked with the files the verifier named for it, as ADR-0404 §6 has it, and a criterion met in part is still never ticked"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [design/conventions/work-management.md, design/conventions/delegation.md, flai/internal/harness/harness.go, design/system/workflow.md, design/system/agent-context.md, docs/users/flai.md]
    test: "TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview; found met by verifier 1, and again by verifier 2 after the fix"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: Where the harness has no sub-agents or the verifier is off, the agent reviews the diff itself while the close-out runs, in the same order
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go, design/system/workflow.md, design/system/agent-context.md]
    test: "flai/internal/harness/harness_test.go, the verifier-off prompt's ordered list; found met by verifier 1"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: "A new ADR records the order and what it changes of ADR-0405 §1 and §5, and `work-management.md` and `delegation.md` with their template copies, the verifier's definition and its template copy, the story agent's prompt in `flai/internal/harness`, `design/system/workflow.md`, `design/system/agent-context.md`, `docs/users/flai.md`, and `docs/users/flaiover.md` say the same, as ADR-0405 §8 lists them"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md, design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, template/root/design/conventions/delegation.md, ".claude/agents/verifier.md", template/root/.claude/agents/verifier.md, flai/internal/harness/harness.go, design/system/workflow.md, design/system/agent-context.md, docs/users/flai.md, docs/users/flaiover.md]
    test: "verifier 1 read each against ADR-0416 and found only docs/users/flai.md short; verifier 2 found it met after the fix"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: "`template/CHANGELOG.md` records the convention change"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [template/CHANGELOG.md]
    test: "the close-out's template tier at bf172ae3a; found met by verifier 1"
    by: agent-S-1090
    at: 2026-12-30T09:46:54Z
  - criterion: "`flai guard` and the tools let a story's agent wait for the close-out's `verified` event while its verifier runs, or the convention says how the agent waits for both, and a test or a tried run recorded in the narrative shows the two running at once"
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/system/agent-context.md, flai/internal/harness/harness.go]
    test: "the tried run in wip/agents/S-1090.md, Decisions: the two overlapped 12 s in round 1 and 15 s in round 2, and no call was refused; found met by verifier 3"
    by: agent-S-1090
    at: 2026-12-30T09:48:10Z
  - criterion: The story's narrative records its own close-outs and verifier runs, with their times, beside the table in the Goal
    commit: bf172ae3a19a86e492ae1d917fbf89eaf4c6e265
    files: [docs/users/flai.md, flai/internal/harness/harness_test.go]
    test: "the record itself is wip/agents/S-1090.md, Decisions, kept in the main checkout; the files are the fix its second round reviewed. Verifier 3 checked its times against flai's record"
    by: agent-S-1090
    at: 2026-12-30T09:48:10Z
---
# S-1090 The verifier's first review runs while the close-out runs, and a fix after a review costs one close-out and a review of the fix

## Goal

Since [ADR-0405](../../../design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md) (2026-12-29), a story's agent has a fresh verifier review the whole diff once the close-out has passed, before every move to review, and a fix after the review costs a commit, a new close-out, and a review at the new head (§1, §5). The steps run one after another: the agent waits for the close-out with nothing to do, then waits for the review, and each review that finds something starts both again.

The four stories accepted between 05:44 and 07:29 UTC on 2026-12-30 show what that costs:

| Story | In progress to review | Close-outs | Verifier runs | Time in close-outs |
|-------|-----------------------|------------|---------------|--------------------|
| S-1048 | 72 min | 5 | 4 | 36 min |
| S-1081 | 91 min | 3 | 3 | 59 min |
| S-1085 | 89 min | 3 | 2 | 17 min |

S-1048's code and first documents were committed 24 minutes after it started. Its first review found three things, and the two reviews after it each found another wording in the documents the fix had just changed, so each cost a further round.

The goal is fewer rounds for the same review. The first review does not need the close-out's verdict: it reads the diff against the criteria, and the close-out runs the tests. So the agent hands the diff to the verifier when it asks for the first close-out, and fixes what both find in one commit. After a fix, the review that follows reads what the fix changed and the criteria and findings the review before it named, rather than the whole diff afresh. The move to review still needs a close-out passed at the head and every criterion found met by a review that covers the head.

## Acceptance criteria

- [x] The conventions and the story agent's prompt have the agent hand the diff `main...story/S-nnnn` and each criterion to a verifier when it asks flai serve for the first close-out, and take up the review's findings and the close-out's verdict together, so that one commit carries the fixes for both
- [x] After a fix, the agent hands a verifier the diff from the reviewed head to the new head, the criteria the review before it found unmet, its other findings, and each criterion it found met whose named files the fix changed (TH-1757); the verifier answers for each whether it is now met, and names anything the fix itself broke. No whole review of `main...story/S-nnnn` runs again unless the fix changed files outside what the findings named
- [x] Before the move to review, a close-out has passed at the branch's head, and every criterion has been found met by a review, the first or one of a fix, that covers the changes up to that head: a criterion is ticked with the files the verifier named for it, as ADR-0404 §6 has it, and a criterion met in part is still never ticked
- [x] `flai guard` and the tools let a story's agent wait for the close-out's `verified` event while its verifier runs, or the convention says how the agent waits for both, and a test or a tried run recorded in the narrative shows the two running at once
- [x] Where the harness has no sub-agents or the verifier is off, the agent reviews the diff itself while the close-out runs, in the same order
- [x] A new ADR records the order and what it changes of ADR-0405 §1 and §5, and `work-management.md` and `delegation.md` with their template copies, the verifier's definition and its template copy, the story agent's prompt in `flai/internal/harness`, `design/system/workflow.md`, `design/system/agent-context.md`, `docs/users/flai.md`, and `docs/users/flaiover.md` say the same, as ADR-0405 §8 lists them
- [x] `template/CHANGELOG.md` records the convention change
- [x] The story's narrative records its own close-outs and verifier runs, with their times, beside the table in the Goal

## Tasks
- T-4684 An ADR has the first review run beside the first close-out and a fix reviewed on its own, refining ADR-0405 §1 and §5
- T-4685 The conventions and the verifier's definition have the first review run beside the close-out, and a fix reviewed on its own
- T-4686 The workflow, sub-agent, and CLI designs and the user guides say when the first review runs and what a fix's review reads
- T-4687 The story agent's prompt has the review run beside the close-out and a fix reviewed on its own, with and without a verifier
- T-4688 Close the story out in the new order, and record its close-outs and reviews with their times beside the Goal's table

## Notes

Written by the assistant on 2026-12-30 at the operator's request, from the reading of S-1048, S-1068, S-1081, and S-1085 in the assistant's conversation. The figures are from each story's `usage` and transitions and from the close-out jobs in flai serve's log.

- This changes a decision the operator took on 2026-12-29. What ADR-0405 guards stays: no story reaches review with a criterion no review found met, and no part of a criterion is ticked. What changes is when the first review runs and how wide the review after a fix is. The plan should put the two choices to the operator on a thread before the ADR is written, with ADR-0405's own reasons for the order beside them.
- The risk of a narrower second review is a fix that breaks a criterion the first review found met, in a file the fix did not seem to touch. Criterion 2 widens the review when the fix leaves the files the findings named; the plan may choose another bound.
- `flai guard` keeps a story's agent from waiting on its sub-agents with `wait_for_events`; criterion 4 is there because of it.
- The companion story has a close-out after a fix run again only the tiers the fix's paths select. This one lowers the number of rounds; that one what each costs. Neither waits for the other.

### Planning

Planned by planner-S-1090 on 2026-12-30. The plan's thread is TH-1759.

Open with the operator, TH-1757: when the first review runs, and how wide the review after a fix is. The planner and the orchestrator recommend 1a and 2a: beside the close-out; and the fix, the unmet criteria and findings, and each met criterion whose named files the fix changed. That last group goes beyond criterion 2's words. T-4684 does not start before the answer.

How the agent waits for both (criterion 4): it asks for the close-out, which answers at once, then launches the verifier in the foreground. When the review returns, no sub-agent runs, so `flai guard` lets `wait_for_events` through (ADR-0092, ADR-0315), and an event that came meanwhile is reported at that look. So the guard and the tools need no change, and the tried run is T-4688.

Touches, where each came from. The story declared none:

| Touch | Source |
|-------|--------|
| `design/conventions/work-management.md`, `design/conventions/delegation.md`, their copies under `template/root/`, `.claude/agents/verifier.md`, `template/root/.claude/agents/verifier.md`, `template/CHANGELOG.md` | Criteria 1, 2, 5, 6, and 7 (T-4685). |
| `design/adrs/README.md` | Design. The ADR index, which flai generates. The ADR's own file has no name yet (T-4684). |
| `flai/internal/harness/harness.go`, `harness_test.go` | Criterion 6 and layout. `delegation` and `review` write the prompt, and a test there requires today's order (T-4687). |
| `design/system/workflow.md`, `design/system/agent-context.md`, `docs/users/flai.md`, `docs/users/flaiover.md` | Criterion 6 (T-4686). |
| `design/system/flai-cli.md` | Co-change (46%), and a search for the verifier. Its `flai serve agent` row still says the verifier is used only for a large diff (T-4686). |
| `design/system/workflow-agents.md` | Layout, by the same search. Its table says the verifier reads the last `flai verify` result (T-4686). |

Not taken:

- The other paths `flai touches suggest` lists, such as `docs/operators/index.md`, `docs/operators/settings.md`, `design/system/strategic-agents.md`, and `design/system/flaiover-dashboard.md`. The story adds no command and no setting, and the orchestrator's own verifier is unchanged.
- `flai/internal/guard`, `flai/cmd/guard.go`, and `flai/internal/mcpserver`. Neither the guard's refusal nor the tools' descriptions contradict the new order.
- `design/conventions/git.md`, which names the close-out and not the review.

No folder touch, and no `after`. The companion, S-1089, writes nothing this story reads. S-0998 moves the prompt's text, and S-1001 the verifier's definition, into role files; T-4687 and T-4685 say what to do if either lands first.

The story changes a file under `.claude/`, so the operator alone accepts it (ADR-0106).

Tasks: T-4684, then T-4685 and T-4686 together, then T-4687, then T-4688.

Figures:

- Forecast 1h45m. `flai forecast` gives 1h, from a median over only 4 stories, times size 24. It was raised because S-1069 changed nearly the same files and took 1h52m of agent time against a forecast of 42m. The delivery is flai's, 23:02 UTC on 2026-12-30, moved by the same 45 minutes.
- Cost of delay 150 USD a week, as `flai cod` works it out from the 1h of time lost per cycle set on TH-1758, at `planning.hour_rate` 150. It stands unadjusted. The 1h is an estimate: about eight stories a week, each saved one close-out of about 7 minutes.
- 2026-12-30T09:52:46Z: moved to validate: approved by alex at 2026-12-30T09:48:56Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
