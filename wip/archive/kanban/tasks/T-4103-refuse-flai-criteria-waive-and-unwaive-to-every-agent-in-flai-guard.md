---
id: T-4103
type: task
nature: remediation
title: Refuse flai criteria waive and unwaive to every agent in flai guard
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:17Z
updated: 2026-12-15T20:48:43Z
transitions:
  - to: ready
    at: 2026-12-15T20:48:42Z
    by: agent-S-0969
  - to: in-progress
    at: 2026-12-15T20:48:42Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T20:48:42Z
    by: agent-S-0969
stream: S-0969
tags: [cli]
touches: [flai/internal/guard/guard_rules.go, flai/internal/guard/guard_test.go]
after: [T-4101]
usage:
  source: log
  seconds: 0
  models: []
---
# T-4103 Refuse flai criteria waive and unwaive to every agent in flai guard

## Work

Make the waiver the operator's alone, as T-4101's ADR says. In `flai/internal/guard/guard_rules.go`, refuse `flai criteria waive` and `flai criteria unwaive`, in any form a shell line takes, to every session `flai serve` started, every sub-agent, and every strategic role, the orchestrator included, as `operatorsOnly` refuses the operator's other commands. The refusal says the waiver is the operator's and to ask on a thread on the story, opened `operator_only`, naming each criterion and why. Keep `flai criteria list` a read for every agent (`flai/internal/guard/guard_tables.go`), and `tick` and `untick` the story's agent's as today.

Waits for T-4101: the ADR names who may waive. It needs no code of T-4102's, since the guard matches the command line.

## Done when

- `flai/internal/guard/guard_test.go` shows `waive` and `unwaive` refused to the story's agent, a sub-agent, the planner, and the orchestrator, and allowed in the operator's own session; `TestOnlyTheStorysAgentTicksCriteria` still passes.
- `flai test` passes on the changed paths.

## Notes
