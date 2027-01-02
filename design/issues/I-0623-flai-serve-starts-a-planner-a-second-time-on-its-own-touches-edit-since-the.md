---
id: I-0623
title: flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow
class: efficiency
status: open
count: 1
cost: 1m
first_reported: 2026-12-31T14:25:48Z
last_reported: 2026-12-31T14:25:48Z
updated: 2027-01-02T09:00:07Z
---

# I-0623 flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow

## Description
flai serve starts a planner a second time on its own touches edit, since the planner's shell writes as system-flow

## Instances

### 2026-12-31T14:25:48Z
Story: S-1124.
On 2026-12-31 planner-S-1124 added touches with the flai command in its shell. Its run ended at 14:23:22Z, and flai serve started a second planner on the story at 14:23:41Z with the trigger 'edited touches by system-flow'. That run took 46 s, cost 0.66 USD, and changed nothing. ADR-0084 leaves out an edit a planner made, and flai/internal/serve/replan.go tells one by the name it was written under. The git-ignored .claude/settings.local.json sets FLAI_AGENT to system-flow, which is the likely reason the planner's shell writes under that name rather than planner-S-1124. wip/agents/planner.md holds 14 runs with this trigger, S-1117, S-1120, and S-1123 the same day among them. Not checked: how many of the 14 followed the planner's own edit. Some of them did change the plan. Each second run also starts the orchestrator again. Possible fixes: record the run's own name whatever the settings file says, or tell a planner's edit by FLAI_ROLE, as workitem.IsPlanner does.

## Remediation

Story S-1198 remediates this issue, created from it at 2027-01-02T09:00:07Z.
