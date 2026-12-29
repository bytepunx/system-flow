---
id: T-4619
type: task
nature: improvement
title: An orchestrator, planner, or role that cannot be started for a reply keeps the reply awaiting it, and a role started for one is told the thread
status: done
parent: S-1063
owner: alex
created: 2026-12-29T11:33:47Z
updated: 2026-12-29T12:17:41Z
transitions:
  - to: ready
    at: 2026-12-29T11:33:53Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T11:33:53Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T12:17:41Z
    by: agent-S-1063
stream: S-1063
tags: []
touches: [flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/replan.go, flai/internal/serve/plan.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/replan_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/strategic-agents.md, design/system/agent-narrative.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/internal/roles/start.go, flai/internal/roles/start_test.go]
usage:
  source: log
  seconds: 2628
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 641
      output: 101858
      cache_read: 15481460
      cache_write: 1090819
      cost: 10.9649
---

# T-4619 An orchestrator, planner, or role that cannot be started for a reply keeps the reply awaiting it, and a role started for one is told the thread

## Work

## Done when

## Notes
