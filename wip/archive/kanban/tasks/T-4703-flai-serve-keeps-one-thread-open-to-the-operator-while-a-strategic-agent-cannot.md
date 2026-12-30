---
id: T-4703
type: task
nature: remediation
title: flai serve keeps one thread open to the operator while a strategic agent cannot be started or an open story holds a refused option
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:38:05Z
updated: 2026-12-30T15:12:26Z
transitions:
  - to: ready
    at: 2026-12-30T14:32:11Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T14:32:12Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T15:12:26Z
    by: agent-S-1091
stream: S-1091
tags: [cli]
touches: [flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/agents_launch.go, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go]
after: [T-4702]
usage:
  source: log
  seconds: 2414
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 955
      output: 65723
      cache_read: 7656358
      cache_write: 954758
      cost: 8.2958
---
# T-4703 flai serve keeps one thread open to the operator while a strategic agent cannot be started or an open story holds a refused option

## Work

Waits for T-4702, whose list of the open stories with a refused option it reads. Build it after `flai/internal/serve/checks_thread.go`, which keeps one thread on `system-flow.yaml` by state, and call it from the launcher's look in `agents_launch.go`, beside `noteChecksThread`.

The thread is open while there is something to name:

- **A strategic agent that could not be started.** The newest run of the planner, the orchestrator, the analyzer, the curator, or a role the project defines is one that failed before it ran (`AgentRun.Error`). Take each role's newest run over all its items, so that 665 failed planner starts are one line. A start held for the budget, an image job, or the MCP server records no failed run.
- **An open story whose own agent block holds a refused option**, from T-4702's list.

What it does:

- Its text names each agent with the reason its start gave, and each story with the option. It sends the operator to the Agents page, `/settings/agents`, or to the story's editor. It names no command, as `operator_text_test.go` holds.
- It is recorded in the serve folder, by project, so that it is opened once and not again after a restart. A new entry is written only when the list changes.
- A failed start whose cause was a refused option leaves the list once T-4699's function refuses it no more, without waiting for the role's next start. Any other failed start leaves it once a later run of that role starts.
- It is resolved with an entry that says why, once the list is empty. One the operator resolved while the same list stands is not opened again.
- An agent the operator turned off, by `enabled: false` or its host action, is not named.

## Done when

- A test reproduces I-0586: with `roles.explore.config.effort` in the default agent, the orchestrator, the planner, and the curator fail to start. One thread names all three with the adapter's reason. A second look, and a hundred more failed planner starts, add nothing.
- A test sets the default right and leaves a story made meanwhile with the refused option: the thread then names that story alone, and is resolved once the story's option is removed.
- Tests cover a restart of `flai serve` with the thread open, a lost record, a thread that cannot be opened or resolved, which the next look tries again, and a thread the operator resolved while the list stands.
- Tests cover a start held for the budget and one held for an image job, which open no thread, a failed start with another cause, such as a harness that is disabled, and an agent turned off.

## Notes
