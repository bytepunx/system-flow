---
id: S-1064
type: story
nature: remediation
title: An agent ticks a criterion only once a check against the diff at the branch head finds it met, with evidence, and a criterion met in part stays unticked until it is met or waived
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:02:34Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [cli, conventions]
topics: [acceptance, workflow, testing]
touches: [flai/internal/mcpserver/criteria.go, flai/cmd/criteria.go, flai/internal/itemedit/criteria.go, flai/internal/workitem/rules.go, design/conventions/work-management.md, template/design/conventions/work-management.md, design/conventions/delegation.md, template/design/conventions/delegation.md, design/system/flai-cli.md, design/adrs/README.md, flai/internal/workitem/evidence.go, flai/internal/workitem/evidence_test.go, flai/internal/workitem/item.go, design/system/work-hierarchy.md, flai/internal/itemedit/criteria_test.go, flai/internal/mcpserver/criteria_test.go, flai/cmd/criteria_test.go, flai/internal/hostapi/writes_items.go, flai/internal/verify/evidence.go, flai/internal/verify/evidence_test.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, template/root/design/conventions/work-management.md, template/root/design/conventions/delegation.md, template/root/.claude/agents/verifier.md, ".claude/agents/verifier.md", template/CHANGELOG.md, docs/users/flai.md, docs/users/flai-reference.md]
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
      seconds: 36
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 82
          cache_read: 464426
          cache_write: 54319
          cost: 0.1972
draft: true
forecast:
  duration: 1h45m
  delivery: 2026-12-25T17:10:00Z
  basis: "Its own forecast of 1h45m; 38th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060, S-1061, S-1062 and S-1063."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1064 An agent ticks a criterion only once a check against the diff at the branch head finds it met, with evidence, and a criterion met in part stays unticked until it is met or waived

## Goal

A ticked criterion means the criterion is met at the story's branch head, never only that the agent believes it is. Today `criteria_tick` takes only the numbers. S-1033's agent ticked all seven criteria in one call after its close-out passed, although it had filed I-0531 for part of what criterion 5 names. S-1032's agent ticked criterion 2 as soon as its first layer's tests passed. The orchestrator's verifier found both unmet in review (TH-1623, TH-1624), and both stories were accepted with the gaps.

## Acceptance criteria

- [ ] `criteria_tick` and `flai criteria tick` take, for an agent, evidence for each criterion they tick: the commit, the changed files that meet it, and the test or check that shows it. A tick without evidence is refused, saying what to give. The evidence is kept with the story and shown by `flai criteria list`, `item_get`, and the dashboard's review page. The operator's tick from the dashboard needs none.
- [ ] Before the move to review, the story's agent has its verifier sub-agent review the diff `main...story/S-nnnn` at the head against each criterion, as the orchestrator's verifier does, naming for each the files that meet it or what is missing. It unticks each criterion the review finds unmet, then fixes it or asks for a waiver. `design/conventions/work-management.md` and `delegation.md`, and their template copies, say so.
- [ ] The move to `review` refuses a story with a ticked criterion whose evidence names a commit that is not the branch head or an ancestor of it, or names a file the branch no longer changes, saying which criterion to check again.
- [ ] `work-management.md` and its template copy say that a criterion met only in part is never ticked. The agent works the rest, or asks the operator to waive the part with `thread_open` and `operator_only`, naming it. An issue filed for part of a criterion does not meet that part.
- [ ] Tests cover the success path and its failure paths: a tick with evidence is kept and listed; a tick without evidence is refused; evidence naming a commit not on the branch, and a file the branch no longer changes, each refuse the move to review; the operator's tick needs none; a criterion the verifier review finds unmet is unticked.
- [ ] `design/system/flai-cli.md` describes the evidence, where it is kept, and the move's new refusal.

## Tasks
- T-4527 An ADR records evidence on a tick, the verifier's review before every move to review, and the move's refusal of stale evidence, amending ADR-0110
- T-4528 A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers
- T-4529 The work-management and delegation conventions and the verifier's definition have a criterion checked against the diff at the head before it is ticked, and a part never ticked
- T-4530 criteria_tick and flai criteria tick take evidence per criterion, flai criteria list shows it, and the dashboard's tick needs none
- T-4531 The move to review refuses a ticked criterion whose evidence names a commit off the branch or a file the branch no longer changes
- T-4532 The review page shows each ticked criterion's evidence
- T-4533 The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 4): agents must never tick criteria that have not been met. See E-0045's Notes.

No flai code ticks a story's criteria by itself, except `flai formula stop` for a formula's own story. The ticks on S-1032 and S-1033 were the agents' own `criteria_tick` calls, in their logs under `~/.flai/serve/agents/`.

ADR-0110 started a verifier only for the review, and only when the review pays. This story makes that review a step before every move to review. Planning should weigh its cost against the stories it would have caught, and may need an ADR for that change.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- `criteriaTick` (`flai/internal/mcpserver/criteria.go`) calls `itemedit.Tick` and checks only the hash, the box numbers, and the editable state. `flai criteria tick` (`flai/cmd/criteria.go`) does the same. The dashboard ticks through the host method `item.criteria` (`flai/internal/hostapi/writes_items.go`), which runs that command.
- The only check of criteria against the diff is the orchestrator's acceptance evidence (`unevidenced`, `flai/internal/preview/orchestrator.go`).
- The operator's waivers are a front-matter block (`flai/internal/workitem/waivers.go`). The evidence can be kept the same way, beside them.
- The move's rules cannot run git from `workitem`. The evidence check reaches the move as a callback in `MoveChecks`, as `verify.RebaseCheck` does, set in `flai/cmd/move.go` and the MCP `item_move` handler.

Weighing the verifier before every move (the Notes' question): S-1032 and S-1033 were two of the 21 stories through the lane since 2026-12-18, and each cost a story of rework. A verifier run reads the diff and the criteria, not the suite, so it costs far less than a story. The plan writes an ADR that amends ADR-0110 first (T-4527's layer), and the plan thread asks the operator to confirm the trade.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/mcpserver/criteria.go`, `flai/cmd/criteria.go`, `flai/internal/itemedit/criteria.go`, `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/conventions/delegation.md`, `design/system/flai-cli.md` | Declared. |
| `template/design/conventions/work-management.md`, `template/design/conventions/delegation.md` | Declared. No such paths exist: the template's copies are under `template/root/design/conventions/`, added below. Kept since the story declared them. The plan thread proposes dropping them. |
| `design/adrs/README.md` | Design. The ADR's index, which flai generates. The ADR file itself widens the task's touches when it is committed: its number is not known yet. |
| `flai/internal/workitem/evidence.go`, `evidence_test.go`, `item.go`, `design/system/work-hierarchy.md` | Layout. The evidence block in front matter, beside `waivers`, and its schema. |
| `flai/internal/itemedit/criteria_test.go`, `flai/internal/mcpserver/criteria_test.go`, `flai/cmd/criteria_test.go`, `flai/internal/hostapi/writes_items.go` | Layout. The tick with evidence, and the operator's tick without. |
| `flai/internal/verify/evidence.go`, `evidence_test.go`, `flai/internal/workitem/rules_test.go`, `transition.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go` | Layout. Criterion 3: the git check and its two callers. |
| `flaiover/src/lib/review.ts`, `review.test.ts`, `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts` | Layout. Criterion 1: the review page shows the evidence. `criteriaOf` is in `review.ts`. |
| `template/root/design/conventions/work-management.md`, `delegation.md`, `template/root/.claude/agents/verifier.md`, `.claude/agents/verifier.md`, `template/CHANGELOG.md` | Co-change and design. The conventions' template copies, and the verifier's definition, which reports a criterion met in part as not met. |
| `docs/users/flai.md`, `docs/users/flai-reference.md` | Co-change. `flai criteria tick` gains flags. The reference is generated from the command's help. |

No folder touch beyond what the story declared, and it declared none. Write each convention change as a bullet of its own: S-1062, S-1065, and S-1067 also change `work-management.md`. S-1066 also changes `Review.svelte`. A trial merge judges that.

`after`: none.

Figures:

- Forecast 1h45m, raised from `flai forecast`'s 35m at size 15 (6 criteria, 9 touches). The plan names 37 touches across flai, flaiover, the template, and an ADR. The plan thread proposes splitting the story in two. With the split, each part is about 1h.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
