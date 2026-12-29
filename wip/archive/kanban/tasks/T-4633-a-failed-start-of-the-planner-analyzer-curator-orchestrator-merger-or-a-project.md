---
id: T-4633
type: task
nature: feature
title: A failed start of the planner, analyzer, curator, orchestrator, merger, or a project role keeps its step kept to a shell, and its page draws it
status: done
parent: S-1071
owner: alex
created: 2026-12-29T19:34:38Z
updated: 2026-12-29T19:44:21Z
transitions:
  - to: ready
    at: 2026-12-29T19:35:24Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T19:35:25Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T19:44:20Z
    by: agent-S-1071
stream: S-1071
tags: [flai, flaiover]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/internal/serve/plan.go, flai/internal/serve/curate.go, flai/internal/serve/analyze.go, flai/internal/serve/role.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/start_test.go, flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlanAction.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/RolePage.svelte, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, flai/cmd/serve_actions_test.go, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlanAction.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts]
usage:
  source: log
  seconds: 535
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 339
      output: 8928
      cache_read: 2031065
      cache_write: 80393
      cost: 1.2292
---
# T-4633 A failed start of the planner, analyzer, curator, orchestrator, merger, or a project role keeps its step kept to a shell, and its page draws it

## Work

The verifier's review of S-1071 at fa8483165 found criterion 1 met for a story's agent alone. The six other starts, in `plan.go`, `curate.go`, `analyze.go`, `role.go`, `merger.go`, and `orchestrate_hold.go`, make their refusal again from the words the run records, so a provider's key that is unset gives no `reason` or `guide` there. `PlannerPanel`, `PlanAction`, `AnalyzerPanel`, `OrchestratorPanel`, and `RolePage` draw the message alone.

- Keep the error of each start that failed on the launcher, and give its steps, buttons and shell-only alike, to the refusal of every start.
- Draw `Refusal` under the message on those five.
- Remove the re-wrap of a `rule:` error in `agentNow`: no `Refused` carries a shell-only step.

## Done when

- A test of each of the six starts with an unset key finds the guide's reason and section on its error, and fails on the code before the change.
- A test of each of the five components finds the reason and **Why** under the message.
- The design and the user guide say so.

## Notes
