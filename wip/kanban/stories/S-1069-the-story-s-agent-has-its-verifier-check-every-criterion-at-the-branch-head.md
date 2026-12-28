---
id: S-1069
type: story
nature: remediation
title: The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part
status: backlog
parent: E-0045
owner: alex
created: 2026-12-28T20:01:06Z
updated: 2026-12-28T23:38:29Z
transitions: []
tags: [cli, conventions]
topics: [acceptance, workflow, testing]
touches: [design/adrs/README.md, design/conventions/work-management.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/.claude/agents/verifier.md, ".claude/agents/verifier.md", template/CHANGELOG.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/criteria_test.go, design/system/workflow.md, design/system/agent-context.md, docs/users/flaiover.md, docs/users/flai.md]
after: [S-1064]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 106
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 18
          output: 106
          cache_read: 936266
          cache_write: 114844
          cost: 1.1706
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
  delivery: 2026-12-29T15:19:00Z
  basis: "Its own forecast of 42m; 27th in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057, S-1061, S-1065, S-1070, S-1066, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1063 and S-1067."
  by: flai
  at: 2026-12-28T23:38:29Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:05:02Z
---
# S-1069 The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part

## Goal

A second reader checks a story's criteria against its diff before the story reaches review, every time. Today the story's agent checks its own work, and starts a verifier only when the diff is too large to read itself (ADR-0110). S-1032's and S-1033's agents each ticked a criterion that was not met, S-1033's although it had filed I-0531 for the part that was missing. The orchestrator's verifier found both only in review (TH-1623, TH-1624), and both stories were accepted with the gaps.

## Acceptance criteria

- [ ] Before the move to review, the story's agent has its verifier sub-agent review the diff `main...story/S-nnnn` at the head against each criterion, as the orchestrator's verifier does, naming for each the files that meet it or what is missing. It unticks each criterion the review finds unmet, then fixes it or asks for a waiver. `design/conventions/work-management.md` and `delegation.md`, and their template copies, say so.
- [ ] `work-management.md` and its template copy say that a criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part.
- [ ] Tests cover the success path and its failure paths: the prompt of every story agent, on the host and in a container, asks for the verifier's review before the move to review; a criterion the verifier review finds unmet is unticked, which drops its evidence, and the move to review is refused until it is met or waived.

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
