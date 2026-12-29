---
id: T-4581
type: task
nature: remediation
title: A story with a waived criterion is approved, validated, landed, and published end to end, and flai's help says so
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:45Z
updated: 2026-12-29T07:25:47Z
transitions:
  - to: ready
    at: 2026-12-29T07:05:25Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T07:05:25Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T07:25:47Z
    by: agent-S-1070
stream: S-1070
tags: [cli]
touches: [flai/cmd/accept_waived_test.go, flai/cmd/workitems_test.go, flai/cmd/criteria.go, flai/cmd/accept.go, flai/cmd/queue.go, flai/internal/itemedit/criteria.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/queue.go, docs/users/flai-reference.md, flai/internal/guard/guard_rules.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/cmd/guard.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_formula_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/state.go]
after: [T-4580]
usage:
  source: log
  seconds: 1222
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 288
      output: 21456
      cache_read: 2464586
      cache_write: 281424
      cost: 2.5525
---
# T-4581 A story with a waived criterion is approved, validated, landed, and published end to end, and flai's help says so

## Work

It waits for T-4580, whose rules it drives through the commands.

- `flai/cmd/accept_waived_test.go`, a new file, runs the commands on a scratch project with git, with the helpers `accept_lane_test.go`, `accept_approve_test.go`, and `accept_orchestrator_test.go` have:
  - On a workflow with the validating lane, a story with one criterion ticked and one waived is approved with `flai accept` in review, lands with `flai accept --lane`, and is done and archived. Its box is still unticked and its waiver is still there. `flai check --strict` finds nothing on it afterwards. `flai release --pending --dry-run` lists it as pending.
  - On the baseline workflow, with no lane, `flai accept` lands the same story in one step.
  - The orchestrator's acceptance lands it with evidence for the ticked criterion alone.
  - Each of the three refuses, merging nothing, for a story with a second criterion neither ticked nor waived, and for one whose waiver was ended in review with `flai criteria unwaive`.
- Help and messages that become wrong: `flai criteria`'s long text, which says done needs every criterion ticked; `waive`'s short text and `--reason`; `flai accept` and `flai queue add` on `--by orchestrator`; the MCP tools `accept` and `queue_add`; and the comment on `Criterion.Waived` in `itemedit/criteria.go`. Each says a criterion is ticked or waived by the operator, and that the evidence needs no item for a waived one.
- Regenerate `docs/users/flai-reference.md` with `make flai-reference`.
- `queue_test.go` and `workitems_test.go` drive a story with an unticked or waived criterion. Change what they expect only where the rule changed.

## Done when

- The end-to-end cases above pass, the refusals included.
- `flai criteria --help`, `flai accept --help`, and `flai queue add --help` say nothing that asks for a waived criterion to be ticked, and `TestReferenceIsCurrent` passes.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1070. S-1064 also changes `flai/cmd/criteria.go`: sync first if it has landed.
