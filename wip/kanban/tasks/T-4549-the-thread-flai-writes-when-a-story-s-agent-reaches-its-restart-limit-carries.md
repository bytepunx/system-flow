---
id: T-4549
type: task
nature: improvement
title: The thread flai writes when a story's agent reaches its restart limit carries Restart the agent and Allow one more restart
status: done
parent: S-1056
owner: alex
created: 2026-12-25T07:03:38Z
updated: 2026-12-25T08:12:25Z
transitions:
  - to: ready
    at: 2026-12-25T07:27:42Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-25T07:27:43Z
    by: agent-S-1056
  - to: done
    at: 2026-12-25T08:12:25Z
    by: agent-S-1056
stream: S-1056
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go]
after: [T-4484]
usage:
  source: log
  seconds: 2682
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 354
      output: 11782
      cache_read: 3280108
      cache_write: 116775
      cost: 1.6776
---
# T-4549 The thread flai writes when a story's agent reaches its restart limit carries Restart the agent and Allow one more restart

## Work

TH-1612's proposal 3, and inventory row A33 in `design/system/flaiover-dashboard.md`. The thread `restartEnded` opens in `flai/internal/serve/agents_restart.go`, once a story's agent has reached `agent.auto_restarts`, names `flai serve agent restart`, `flai manifest set agent.auto_restarts`, and `flai serve agent set --auto-restarts`.

- The thread's entry carries `RestartAgent(story)` and `RaiseAutoRestarts(limit + 1)` as actions, through the way a thread flai writes carries actions (ADR-0402 § 2).
- Its words say what stopped the agent and what each button does, and name no command. The host's own limit stays as words, under I-0489, as row C45 says.

## Done when

- [ ] The restart-limit thread's entry carries both actions with the right method and parameters, and its words give no command to type.
- [ ] `agents_restart_test.go` finds both actions.

## Notes

Second layer. It waits for T-4484, whose constructors it uses, and shares no path with T-4485 or T-4486, so the three run together.
