---
id: S-1064
type: story
nature: remediation
title: An agent's tick of a criterion carries evidence, and the move to review refuses evidence that no longer holds at the branch head
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:02:34Z
updated: 2026-12-29T00:24:03Z
transitions:
  - to: ready
    at: 2026-12-28T20:05:41Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-28T20:05:47Z
    by: agent-S-1064
  - to: review
    at: 2026-12-28T23:14:11Z
    by: agent-S-1064
  - to: validate
    at: 2026-12-28T23:54:10Z
    by: flai
  - to: done
    at: 2026-12-29T00:24:03Z
    by: orchestrator
tags: [cli, conventions]
topics: [acceptance, workflow, testing]
touches: [flai/internal/mcpserver/criteria.go, flai/cmd/criteria.go, flai/internal/itemedit/criteria.go, flai/internal/workitem/rules.go, design/conventions/work-management.md, design/system/flai-cli.md, design/adrs/README.md, flai/internal/workitem/evidence.go, flai/internal/workitem/evidence_test.go, flai/internal/workitem/item.go, flai/internal/workitem/store.go, flai/internal/workitem/store_test.go, flai/internal/workitem/unknown.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/fields_test.go, design/system/work-hierarchy.md, flai/internal/itemedit/criteria_test.go, flai/internal/itemedit/itemedit.go, flai/internal/itemedit/bodyticks_test.go, flai/internal/mcpserver/criteria_test.go, flai/cmd/criteria_test.go, flai/internal/hostapi/writes_test.go, flai/internal/verify/evidence.go, flai/internal/verify/evidence_test.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/cmd/items.go, flai/cmd/workitems_test.go, flai/cmd/formula_stop.go, flai/cmd/formula_stop_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/conventions.md, docs/users/flaiover.md, design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md, docs/operators/settings.md, flai/internal/mcpserver/folder.go, design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12312
  priced_by: harness
  turns:
    - day: 2026-12-28
      ceremony: 12
      work: 137
  subagents:
    - type: general-purpose
      runs: 11
      calls: 370
      cost: 18.3987
      last: 2026-12-28T22:04:37Z
    - type: verifier
      runs: 1
      calls: 8
      cost: 0.6149
      last: 2026-12-28T22:45:12Z
  models:
    - model: claude-opus-5-5
      input: 2831
      output: 319876
      cache_read: 56663910
      cache_write: 2541590
      cost: 31.9478
    - model: claude-sonnet-5-6
      input: 18
      output: 9475
      cache_read: 841000
      cache_write: 174406
      cost: 0.6149
  strategic:
    - kind: planner
      seconds: 969
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 238
          output: 86205
          cache_read: 22735318
          cache_write: 322453
          cost: 1.4274
        - model: claude-opus-5-6
          input: 56
          output: 57065
          cache_read: 7342371
          cache_write: 351502
          cost: 5.422
    - kind: orchestrator
      seconds: 446
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 82
          cache_read: 464426
          cache_write: 54319
          cost: 0.1972
        - model: claude-opus-5-6
          input: 56
          output: 382
          cache_read: 2404928
          cache_write: 362024
          cost: 3.1295
        - model: claude-sonnet-5-6
          input: 26
          output: 153
          cache_read: 1735871
          cache_write: 212539
          cost: 1.0242
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: orchestrator
    at: 2026-12-28T19:50:18Z
  value: 75
  by: planner-S-1064
  at: 2026-12-28T19:59:49Z
forecast:
  duration: 2h13m
  delivery: 2026-12-28T22:33:00Z
  basis: "Its own forecast of 2h13m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1061 and S-1062."
  by: flai
  at: 2026-12-28T20:05:46Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:05:01Z
---
# S-1064 An agent's tick of a criterion carries evidence, and the move to review refuses evidence that no longer holds at the branch head

## Goal

A tick on a criterion says what shows it is met, and still holds at the story's branch head when the story goes to review. Today `criteria_tick` takes only the numbers, so a tick means no more than that the agent believes the criterion is met. S-1033's agent ticked all seven criteria in one call after its close-out passed, although it had filed I-0531 for part of what criterion 5 names. S-1032's agent ticked criterion 2 as soon as its first layer's tests passed. The orchestrator's verifier found both unmet in review (TH-1623, TH-1624), and both stories were accepted with the gaps.

## Acceptance criteria

- [x] `criteria_tick` and `flai criteria tick` take, for an agent, evidence for each criterion they tick: the commit, the changed files that meet it, and the test or check that shows it. A tick without evidence is refused, saying what to give. The evidence is kept with the story and shown by `flai criteria list`, `item_get`, and the dashboard's review page. The operator's tick from the dashboard needs none.
- [x] `work-management.md`, its template copy, and the prompt of every story agent say that a tick carries that evidence, and that the agent records it again at the branch head after the close-out, before it moves the story.
- [x] The move to `review` refuses a story with a ticked criterion whose evidence names a commit that is not the branch head or an ancestor of it, or names a file the branch no longer changes, saying which criterion to check again.
- [x] Tests cover the success path and its failure paths: a tick with evidence is kept and listed; a tick without evidence is refused; evidence naming a commit not on the branch, and a file the branch no longer changes, each refuse the move to review; the operator's tick needs none.
- [x] `design/system/flai-cli.md` describes the evidence, where it is kept, and the move's new refusal.

## Tasks
- T-4527 An ADR records the evidence a tick carries, where it is kept, and the move's refusal of evidence that no longer holds, refining ADR-0379
- T-4528 A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers
- T-4529 The work-management convention says a tick carries evidence, checked against the diff at the head
- T-4530 criteria_tick and flai criteria tick take evidence per criterion, flai criteria list shows it, and the dashboard's tick needs none
- T-4531 The move to review refuses a ticked criterion whose evidence names a commit off the branch or a file the branch no longer changes
- T-4532 The review page shows each ticked criterion's evidence
- T-4533 The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal
- T-4560 An agent's edit of a story's body that ticks a criterion is refused, naming the tick that takes evidence
- T-4561 item_get and flai show give the evidence of each ticked criterion
- T-4562 A formula instance's criterion takes its step's task as evidence, and flai formula stop records it
- T-4563 The story agent's prompt says a tick carries evidence, recorded again at the head after the close-out
- T-4564 The workflow and dashboard designs and two user guides say that a tick carries evidence

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 4): agents must never tick criteria that have not been met. See E-0045's Notes.

Split on 2026-12-28, as TH-1636 confirmed and TH-1666 approved. S-1069 took the verifier's review before every move to review, and the rule that a criterion met only in part is never ticked.

No flai code ticks a story's criteria by itself, except `flai formula stop` for a formula's own story. The ticks on S-1032 and S-1033 were the agents' own `criteria_tick` calls, in their logs under `~/.flai/serve/agents/`.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited and split by planner-S-1064 on 2026-12-28, from the code as an explorer read it.

What the code does today:

- `criteriaTick` (`flai/internal/mcpserver/criteria.go`) calls `itemedit.Tick` and checks only the hash, the box numbers, and the editable state. `flai criteria tick` (`flai/cmd/criteria.go`) does the same.
- `item_edit` with a `body` and `flai edit --body-stdin` can tick a box too. The dashboard's item page ticks that way, by sending the whole body through `item.edit`. The host method `item.criteria` runs `flai criteria tick`, and that page does not use it.
- `flai formula stop` ticks through `itemedit.Tick` itself.
- `item_get` lists its fields one by one, so it shows a new block only once a field is added. It does not show `waivers` today.
- `flai criteria waive` tells the operator from an agent with `mover()` (`flai/cmd/move.go`). The tick can judge the same way.
- The move's rules cannot run git from `workitem`. The evidence check reaches the move as a callback in `MoveChecks`, as `verify.RebaseCheck` does, set in `flai/cmd/move.go` and the MCP `item_move` handler, the only two places that fill it.

For the story's agent:

- A sync rebases the branch and gives its commits new names. So evidence recorded before the last sync names a commit that is no longer on the branch, and criterion 3 refuses the move. The close-out syncs too. That is why criterion 2 has the agent record its evidence again after the close-out. The move's refusal says to do this.
- The block is a new front-matter field, so the flai release that carries it raises `flai.minimum`. S-0969 added `waivers` by the same files.
- T-4530 may find that `writes_items.go` needs no change: `item.criteria` runs `flai criteria tick` as the operator already. Its test is what criterion 1 needs.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/mcpserver/criteria.go`, `flai/cmd/criteria.go`, `flai/internal/itemedit/criteria.go`, `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/system/flai-cli.md` | Declared. |
| `design/adrs/README.md` | Design. The ADR's index, which flai generates. The ADR's own file has no name yet. |
| `flai/internal/workitem/evidence.go`, `evidence_test.go`, `item.go`, `design/system/work-hierarchy.md` | Layout. The evidence block in front matter, beside `waivers`, and its schema. |
| `flai/internal/workitem/store.go`, `store_test.go`, `unknown.go`, `front-matter-fields.txt`, `fields_test.go`, `flai/internal/itemedit/itemedit.go` | Layout, added on 2026-12-28. S-0969 changed each to add `waivers` (T-4528). |
| `flai/internal/itemedit/criteria_test.go`, `flai/internal/mcpserver/criteria_test.go`, `flai/cmd/criteria_test.go`, `flai/internal/hostapi/writes_items.go` | Layout. The tick with evidence, and the operator's tick without. |
| `flai/internal/hostapi/writes_test.go` | Co-change, added on 2026-12-28. Where `item.criteria` is tested (T-4530). |
| `flai/internal/verify/evidence.go`, `evidence_test.go`, `flai/internal/workitem/rules_test.go`, `transition.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go` | Layout. Criterion 3: the git check and its two callers. |
| `flai/internal/itemedit/bodyticks_test.go`, `flai/cmd/edit.go`, `edit_test.go`, `flai/internal/mcpserver/items_write.go` | Layout, added on 2026-12-28. The tick by an edit of the body (T-4560). |
| `flai/internal/mcpserver/server_test.go`, `flai/cmd/items.go`, `workitems_test.go` | Layout and co-change, added on 2026-12-28. `item_get` and `flai show` (T-4561). |
| `flai/cmd/formula_stop.go`, `formula_stop_test.go` | Layout, added on 2026-12-28. The ticks of a formula's instance (T-4562). |
| `flai/internal/harness/harness.go`, `harness_test.go` | Co-change, added on 2026-12-28. The prompt that says how to tick (T-4563). |
| `flaiover/src/lib/review.ts`, `review.test.ts`, `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts` | Layout. Criterion 1: the review page shows the evidence. |
| `template/root/design/conventions/work-management.md`, `template/CHANGELOG.md` | Co-change. The template's copy of the convention. |
| `docs/users/flai.md`, `docs/users/flai-reference.md` | Co-change. `flai criteria tick` gains flags. The reference is generated from the command's help. |
| `design/system/workflow.md`, `flaiover-dashboard.md`, `docs/users/conventions.md`, `flaiover.md` | Co-change, added on 2026-12-28. Each states a rule this story replaces (T-4564). |

Dropped, as TH-1636 confirmed: the two touches under `template/design/`, a folder that does not exist. Gone to S-1069 with the split: `design/conventions/delegation.md` and its template copy, and the two copies of the verifier's definition.

Not taken: the other paths `flai touches suggest` lists, such as `docs/operators/settings.md`, `docs/operators/index.md`, and `design/system/project-manifest.md`, since the story adds no setting; and `design/conventions/strategic-agents.md`, since the orchestrator's own acceptance is unchanged.

No folder touch. S-1062, S-1065, S-1067, and S-1069 also change `work-management.md`, and S-1066 changes `Review.svelte`, so write each change as a bullet or sentence of its own. S-0998 moves the prompt's text out of `harness.go`; T-4563 says what to do when it has landed.

`after`: none.

Figures:

- Forecast 2h13m, as `flai forecast` gives it at size 58 (5 criteria, 53 touches). It stands unadjusted. It was 1h45m at 37 touches before the split. The split took five touches away, and the first plan lacked the rest.
- Cost of delay: 75 USD a week, as `flai cod` works it out from the 30m of time lost per cycle set on TH-1664, at `planning.hour_rate` 150. That input was set for the story before the split, and TH-1667 asks for it to be cut to 15m. The value follows the input. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-28T23:54:10Z: moved to validate: approved by orchestrator at 2026-12-28T23:33:57Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 32839d516a017c658b41f24f8e7bd4879730e7ea
- Lane: S-1064-20261228T235411Z
- Enqueued verified: 8bd8f0cf2a1d257c633c0f12b92a1c27fae21fb5
- At: 2026-12-29T00:24:03Z

Verdict: accept. All five criteria are met at 8bd8f0cf2a1d257c633c0f12b92a1c27fae21fb5; one clause in design/system/flai-cli.md names ChangedPaths where the code reads the branch's committed changes, which does not block.

- 1: flai/internal/mcpserver/criteria.go, flai/cmd/criteria.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/itemedit.go, flai/internal/workitem/evidence.go, flai/internal/workitem/item.go, flai/internal/workitem/store.go, flai/internal/mcpserver/server.go, flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte
- 2: design/conventions/work-management.md, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go
- 3: flai/internal/verify/evidence.go, flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/internal/mcpserver/server.go
- 4: flai/internal/mcpserver/criteria_test.go, flai/cmd/criteria_test.go, flai/cmd/move_test.go, flai/internal/mcpserver/items_write_test.go, flai/internal/verify/evidence_test.go, flai/internal/workitem/rules_test.go, flai/internal/hostapi/writes_test.go
- 5: design/system/flai-cli.md
