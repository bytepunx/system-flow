---
id: T-3782
type: task
nature: improvement
title: flai serve opens one thread per served project with checks on while the host holds a host-wide checks list, and resolves it once the keys are gone
status: done
parent: S-0894
owner: alex
created: 2026-12-08T09:02:07Z
updated: 2026-12-08T10:56:47Z
transitions:
  - to: ready
    at: 2026-12-08T10:42:02Z
    by: agent-S-0894
  - to: in-progress
    at: 2026-12-08T10:42:02Z
    by: agent-S-0894
  - to: done
    at: 2026-12-08T10:56:47Z
    by: agent-S-0894
stream: S-0894
tags: [flai]
touches: [flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/agents_launch.go]
usage:
  source: log
  seconds: 885
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 34
      output: 6214
      cache_read: 3206553
      cache_write: 85393
      cost: 1.3271
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 21
          cache_read: 162344
          cache_write: 1178
          cost: 0.0543
---
# T-3782 flai serve opens one thread per served project with checks on while the host holds a host-wide checks list, and resolves it once the keys are gone

## Work

Build the rest of ADR-0341 §4's notice in `flai serve`, after the pattern of ADR-0332's login thread in `flai/internal/serve/budget_thread.go`.

- Add `flai/internal/serve/checks_thread.go` with a per-project note, such as `noteChecksThreads(repo)`, and call it from the launcher's look in `flai/internal/serve/agents_launch.go`, beside `noteLoginThreads`. The launcher gets the project's checks state from `Options.Checks` (`serve.ChecksConfig`: `Enabled` for the `checks` host action, `Refused` non-empty while the host holds a list). That function reads the host configuration at every call, so each look sees a list added or removed without a restart.
- While the project's `checks` action is on and the host holds a list, open one thread to the operator on that project's `system-flow.yaml`. Name the list and the two commands as `config.ChecksConfig.HostWideRefusal` words them: `flai serve checks move --to <root>` and `flai serve checks clear --host-wide` (D-0715). When it opens the thread, log the warning and write one journal entry, as `warnHostWideChecks` in `flai/cmd/serve.go` does at start.
- Open no second thread on a later look or after a restart. Find the open thread by its author and title, as `openLoginThreads` does.
- Once the list is gone, or the project's `checks` action is off, resolve the thread with a reason that says which.
- Keep `flai serve`'s start-up line from S-0886 as it is.

Waits for nothing: it is the first layer.

## Done when

- Tests in `flai/internal/serve/checks_thread_test.go` prove each of these:
  - Each served project with the `checks` action on gets one thread on its `system-flow.yaml`.
  - A project with the action off gets no thread.
  - A host with no list opens no thread.
  - A second look opens no second thread, and neither does a restart.
  - Removing the keys, with `move` or `clear`, resolves each thread.
  - The warning is journalled once per thread opened.
- `flai test` passes on the changed paths.

## Notes
