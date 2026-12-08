---
id: T-3743
type: task
nature: research
title: Accept the ADR with the operator's choices, citing their thread
status: ready
parent: S-0883
owner: alex
created: 2026-12-08T03:15:39Z
updated: 2026-12-08T03:43:48Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:48Z
    by: agent-S-0883
stream: S-0883
tags: [flai]
touches: [design/adrs/README.md]
after: [T-3741]
---
# T-3743 Accept the ADR with the operator's choices, citing their thread

## Work

- Once the operator answers T-3741's thread, write their choices into the ADR's decision, move the options they did not take to its alternatives considered with the reason, and cite the thread.
- Accept it with `flai adr accept`.

Waits for T-3741: it needs the proposed ADR and the operator's answer on its thread.

## Done when

- The ADR is `accepted`, its decision is the operator's choices, and it cites the thread.
- `flai check --strict` is clean on the ADR and the index.

## Notes
