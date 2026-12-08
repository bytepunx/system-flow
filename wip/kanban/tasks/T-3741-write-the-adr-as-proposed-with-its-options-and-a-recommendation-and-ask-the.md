---
id: T-3741
type: task
nature: research
title: Write the ADR as proposed, with its options and a recommendation, and ask the operator on a thread
status: done
parent: S-0883
owner: alex
created: 2026-12-08T03:15:31Z
updated: 2026-12-08T03:47:00Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:48Z
    by: agent-S-0883
  - to: in-progress
    at: 2026-12-08T03:43:50Z
    by: agent-S-0883
  - to: done
    at: 2026-12-08T03:47:00Z
    by: agent-S-0883
stream: S-0883
tags: [flai]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 190
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 46
      output: 15428
      cache_read: 1424861
      cache_write: 98446
      cost: 0.0343
    - model: claude-opus-5-5
      input: 14
      output: 6392
      cache_read: 1087153
      cache_write: 96632
      cost: 1.1184
---
# T-3741 Write the ADR as proposed, with its options and a recommendation, and ask the operator on a thread

## Work

- Read S-0082's design as it stands: `docs/operators/index.md` § The checks host action (S-0082), `design/system/kluster.md` § What the review checks see, and the code the story's Notes name (`config.ChecksConfig`, `serve.ResolveChecks`, `serve/checks.go`).
- Write the ADR with `flai adr new`, status `proposed`, refining ADR-0029. Give each decision its options and a recommendation:
  - where a project's checks are named: the manifest's `checks:` alone, or that and a host-local override keyed by the project's root (`host_actions` and `agent.projects` are keyed so), and which wins;
  - where the timeout is named, beside the commands;
  - where a run's state, cancel file, and log are kept: the project's `.flai-cache`, keyed by story, as E-0037's outcome says;
  - what an upgrade does with the host-wide `checks.commands` and `checks.timeout_minutes`: moved to the projects the operator names, or kept as a warned fallback until moved, what it reaches meanwhile, and what says so (`flai check`, `flai serve`, or both).
- Open one thread on S-0883 asking the operator the override and the upgrade choices, recommendation first.

Waits for nothing: it is the first layer.

## Done when

- The ADR exists under `design/adrs/` with status `proposed`, each decision with its options, a recommendation, and its alternatives considered.
- A thread on S-0883 asks the operator the override and the upgrade choices.

## Notes
