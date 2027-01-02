---
id: D-0749
title: "S-0940 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week): Recommended: set `time_lost_per_cycle: 1h` on S-0940 (150 USD a week), as the planner recommends"
kind: answer
sources: [TH-1445, I-0475, S-0962]
topics: [flai, cli, go, template, conventions, code, all, planning, orchestration]
paths: [flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/replan.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/cmd/plan.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/settings.md, design/adrs/README.md, design/issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md, design/issues/summary.md, design/adrs/0366-flai-serve-starts-the-planner-for-each-epic-and-story-that-lies-unplanned-in.md, design/system/project-manifest.md, docs/users/flaiover.md, flai/internal/harness/harness_test.go, flai/internal/manifest/settings.go, flai/internal/planning/cod.go, design/workflows/roles/planner.md]
date: 2026-12-11
status: absorbed
absorbed_by: "design/conventions/strategic-agents.md#as-the-orchestrator"
asked_again: []
cited: [S-0962, TH-1540, TH-1861]
---

# D-0749 S-0940 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week): Recommended: set `time_lost_per_cycle: 1h` on S-0940 (150 USD a week), as the planner recommends

The operator, alex, answered TH-1445 at 2026-12-11T17:53:32Z.

What was asked:

```text
Recommendation: set `time_lost_per_cycle: 1h` on S-0940, which works out to 150 USD a week (D-0317's rate):
```

The answer:

```text
**Recommended:** set `time_lost_per_cycle: 1h` on S-0940 (150 USD a week), as the planner recommends. Once you confirm, I set it under `set_cost_of_delay`.

**Why 1h:** the cost is your time asking for plans by hand. `flai plan --candidates` lists eight unplanned backlog stories now, S-0932 to S-0939.

**Alternatives:** the planner's `30m` (75 USD a week) if you ask for most plans by hand anyway, or its `2h` if planning is what keeps the board fed while you are away.

**Why this needs you:** S-0940 is in progress and has no epic. I give a first cost of delay input only to a backlog story. You decided the same way for S-0722 (D-0583) and S-0426 (D-0317).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md
```

Since S-0962 this answer is not given again. A cost of delay orders only the stories that wait in the backlog and ready, and S-0940 was in progress, so the figure ordered nothing. The planner's question stayed open and held S-0940's acceptance for 42,269 s (I-0475). Now `flai cod` tells a story that has left ready that it needs no cost of delay input. The planner asks for an input only while the story is in the backlog or ready. The orchestrator, under `plan_backlog_stories`, answers such a question on a started story that the figure orders nothing and resolves the thread, setting no input. `design/conventions/strategic-agents.md` states the rule, under As the planner and As the orchestrator.

Sources: TH-1445, I-0475, S-0962.
