---
id: T-3649
type: task
nature: remediation
title: Open one thread to the operator in each project a failed login holds, and resolve it when the hold clears
status: done
parent: S-0855
owner: alex
created: 2026-11-27T23:59:56Z
updated: 2026-11-29T03:48:29Z
transitions:
  - to: ready
    at: 2026-11-29T03:29:52Z
    by: agent-S-0855
  - to: in-progress
    at: 2026-11-29T03:29:52Z
    by: agent-S-0855
  - to: done
    at: 2026-11-29T03:48:29Z
    by: agent-S-0855
stream: S-0855
tags: [flai]
touches: [flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/budget.go, flai/internal/serve/agents_launch.go, flai/internal/serve/curate.go, flai/internal/serve/curate_test.go]
after: [T-3647]
usage:
  source: log
  seconds: 1117
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 68
      output: 25394
      cache_read: 4880701
      cache_write: 155356
      cost: 2.4588
---
# T-3649 Open one thread to the operator in each project a failed login holds, and resolve it when the hold clears

## Work

Waits for T-3647, since it opens the thread from the login state's set and clear, which that task writes. It also changes `budget.go` after that task.

- Add `flai/internal/serve/budget_thread.go`. When a login state is set, open one thread to the operator in each served project whose agents run on the account. It says what failed, since when, what it holds, and how to renew the login. A state that is extended writes nothing new. When the state clears, resolve the thread with the reason. Follow the way `curate.go` (`raiseCurateLimit`) and `claudecheck.go` open their threads, and record the thread on the state so that it is opened only once.
- Call it from `launcher.budgetChanged` in `budget.go`, for the login kind only. A usage limit keeps its notice alone, as ADR-0209 has it.
- Test in `budget_thread_test.go`: the thread is opened once over several extensions, it is opened in each project the state holds, and it is resolved on a clear by a probe and on a clear by hand.

## Done when

- `flai test` on `flai/internal/serve` passes, with the new cases.
- No login state opens a second thread while the first is open.

## Notes
