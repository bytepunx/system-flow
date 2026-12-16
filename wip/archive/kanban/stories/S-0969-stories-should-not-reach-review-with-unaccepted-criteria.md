---
id: S-0969
type: story
nature: remediation
title: Stories should not reach review with unaccepted criteria
status: done
owner: alex
created: 2026-12-15T19:17:25Z
updated: 2026-12-15T22:28:46Z
transitions:
  - to: ready
    at: 2026-12-15T20:29:03Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-15T20:29:11Z
    by: agent-S-0969
  - to: review
    at: 2026-12-15T22:01:21Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T22:28:46Z
    by: alex
tags: [dashboard, cli]
topics: [workflow, review]
touches: [flaiover/src, flai/cmd, design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md, design/adrs/0089-acceptance-criteria-are-ticked-through-flai-by-number-by-the-story-s-agent-once.md, design/adrs/README.md, design/system/workflow.md, design/system/work-hierarchy.md, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, docs/users/flai-reference.md, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, flai/internal/workflow/rules_test.go, design/workflows/board.md, template/root/design/workflows/board.md, flai/internal/mcpserver/server.go, flai/internal/mcpserver/review_test.go, flai/cmd/move_test.go, "flaiover/src/routes/api/items/[id]/criteria/+server.ts", "flaiover/src/routes/api/items/[id]/criteria/criteria.test.ts", "flaiover/src/routes/items/[id]/+page.svelte", flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/runbooks/change-the-board.md, design/system/kluster.md, design/system/flai-cli.md, docs/operators/settings.md, flai/internal/itemedit/itemedit.go, flai/internal/mcpserver/criteria.go, flai/internal/workitem/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/item.go, flai/internal/workitem/store.go, flai/internal/workitem/store_test.go, flai/internal/workitem/unknown.go, flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/context/context.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/server_test.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/serve_test.go, flai/internal/workflow/testdata/e2e-board.md, flai/internal/workitem/narrative_test.go, flai/internal/workitem/workitem_test.go, design/components/flaiover/src/lib/components/CriterionWaiver.examples.json, design/system/agent-adapters.md, docs/users/conventions.md, flai/cmd/guard.go, flai/internal/guard/call.go, flai/cmd/forge_test.go, flai/cmd/items.go, flai/cmd/move.go, flai/cmd/move_sendback_test.go, flai/cmd/queue_test.go, flai/cmd/serve_actions_test.go, flai/cmd/stream_diff_test.go, flai/cmd/testdata/e2e-suites-board.md, flai/cmd/workitems_test.go, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, flaiover/src/lib/server/inbox.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/waivers.test.ts, flaiover/src/lib/waivers.ts, "flaiover/src/routes/api/items/[id]/move/designer.test.ts", "flaiover/src/routes/items/[id]/item.svelte.test.ts", template/CHANGELOG.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5539
  priced_by: harness
  turns:
    - day: 2026-12-15
      ceremony: 2
      test_runs: 8
      hand_edits: 3
      work: 57
  models:
    - model: claude-opus-5-5
      input: 10989
      output: 117021
      cache_read: 15230716
      cache_write: 815981
      cost: 11.9431
  strategic:
    - kind: planner
      seconds: 515
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 94
          output: 41803
          cache_read: 5373334
          cache_write: 198295
          cost: 0.4025
        - model: claude-opus-5-5
          input: 66
          output: 27210
          cache_read: 6199117
          cache_write: 247821
          cost: 3.7669
    - kind: orchestrator
      seconds: 171
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 226
          cache_read: 1241940
          cache_write: 280708
          cost: 0.5409
        - model: claude-sonnet-5-5
          input: 22
          output: 100
          cache_read: 528051
          cache_write: 68747
          cost: 0.5055
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-15T19:17:25Z
  value: 150
  by: planner-S-0969
  at: 2026-12-15T20:26:46Z
forecast:
  duration: 2h
  delivery: 2026-12-15T22:37:00Z
  basis: "flai forecast's 1h33m (median 136 s per unit over 117 large remediation stories on claude-opus-5-5, size 41) raised to 2h: a baseline rule change spans both sub-projects and reaches tests its touches do not name"
  by: planner-S-0969
  at: 2026-12-15T20:26:46Z
---
# S-0969 Stories should not reach review with unaccepted criteria

## Goal

Stories keep making it to review with unchecked acceptance criteria. The story agent must explicitly ask the operator before doing this rather than the it or any other agent sending the story to review with unaccepted criteria.

## Acceptance criteria
- [x] Stories never reach review with unchecked acceptance criteria without an explicit approval from the operator.

## Tasks
- T-4101 Record the decision: the move to review refuses an unticked criterion the operator has not waived
- T-4102 Add flai criteria waive and unwaive, and the waive verb of the host action item.criteria
- T-4103 Refuse flai criteria waive and unwaive to every agent in flai guard
- T-4104 Refuse the move to review while a criterion is unticked and not waived
- T-4105 Let the operator waive an unticked criterion from the dashboard's item and review pages
- T-4106 Tell agents and operators that review needs every criterion ticked or waived by the operator

## Notes

### Planning

Touches, and where each came from:

- `flaiover/src` and `flai/cmd`: declared by the operator, kept as written. Both are folders. They stay because the operator declared them; the tasks name the files under them (`flai/cmd/criteria.go`, `flai/cmd/criteria_test.go`, `flai/cmd/move_test.go`, and the `flaiover/src` files of T-4105), and flai narrows each folder to those files in the story's claim (ADR-0096). The story may still add a file under either, such as a new flaiover component for the waive control, that no task can name yet.
- Design, from the goal, ADR-0089 (whose §4 this story reverses), and the explorer's read of the code: the new ADR (its number 0379 is predicted; `flai adr new` assigns it), ADR-0089 and the ADR index, `design/system/workflow.md`, `design/system/work-hierarchy.md`, `design/system/flaiover-dashboard.md`.
- Layout, from the explorer's map of where `criteria-ticked` and the criteria commands live: `flai/internal/itemedit/criteria.go`, `flai/internal/workitem/rules.go`, the baseline and the two workflow files, `flai/internal/guard/guard_rules.go` and `guard_tables.go`, `flai/internal/hostapi/writes_items.go`, `flai/internal/mcpserver/server.go` (D-0721: it matches the warning by its words), and each one's tests.
- Co-change, from `flai touches suggest`: `flai/internal/hostapi/writes_test.go`, `docs/users/flai-reference.md` (regenerated for the new subcommands), `docs/users/flai.md`, `docs/users/flaiover.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`. Its other suggestions (`flai/internal/serve/*`, `flai/internal/check/check.go`, `docs/operators/settings.md`) are not changed by this plan: no setting or check rule is added.
- Conventions and docs the change makes untrue: `design/conventions/work-management.md` and its template copy, `docs/operators/runbooks/change-the-board.md`.

Figures:

- Forecast: `flai forecast` gave 1h33m once the touches and tasks were written (median 136 s per unit of size over 117 done remediation stories on claude-opus-5-5 in the large band, times size 41). Raised to 2h. The story changes a baseline rule both sub-projects and the template carry. A refusal where there was a warning can break tests that move a story with unticked criteria to review, beyond the ones T-4104 names. And T-4105 adds a dashboard control with component tests and svelte-check. Delivery is moved back by the same 27 minutes, from 22:10Z to 22:37Z, behind S-0241 in the pull order.
- Cost of delay: 150 USD a week, as `flai cod` works it out from the operator's input (1h lost per 168h cycle at 150 USD an hour). It stands unchanged: the input is the operator's, and nothing in the plan changes it.
- After: none. The story reads no output of another open story.
