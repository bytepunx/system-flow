---
id: T-4426
type: task
nature: improvement
title: The operators guide drops I-0483's shell row, the flai reference lists the method, and I-0483 is closed
status: done
parent: S-1039
owner: alex
created: 2026-12-23T03:59:05Z
updated: 2026-12-24T22:32:30Z
transitions:
  - to: ready
    at: 2026-12-24T22:22:10Z
    by: agent-S-1039
  - to: in-progress
    at: 2026-12-24T22:22:10Z
    by: agent-S-1039
  - to: done
    at: 2026-12-24T22:32:30Z
    by: agent-S-1039
stream: S-1039
tags: [docs]
touches: [docs/operators/index.md, docs/users/flai-reference.md, flai/cmd/serve_budget.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flai.md, design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md, design/issues/summary.md, flaiover/src/lib/server/agent.ts]
after: [T-4424, T-4425]
usage:
  source: log
  seconds: 620
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 44
      output: 10334
      cache_read: 3496001
      cache_write: 92513
      cost: 1.4521
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 18
          cache_read: 74492
          cache_write: 15365
          cost: 0.0337
---
# T-4426 The operators guide drops I-0483's shell row, the flai reference lists the method, and I-0483 is closed

## Work

Criterion 5. It waits for T-4424 and T-4425, which remove the step from the shell.

- `docs/operators/index.md`: drop the row "Clear a budget or login hold before it ends" from [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell), and say where the button is.
- `docs/users/flai-reference.md`, `### flai hostapi`: list the method and its host action.
- Close I-0483 with `flai issue close`, which updates `design/issues/summary.md`.

## Done when

- The guide and the reference say what the code does, and I-0483 is closed.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
