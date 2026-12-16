---
id: T-4137
type: task
nature: improvement
title: "Write the ADR: the operator works through flaiover, and each need for a shell is friction to record and remove"
status: in-progress
parent: S-0977
owner: alex
created: 2026-12-16T16:04:44Z
updated: 2026-12-16T16:15:42Z
transitions:
  - to: ready
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
  - to: in-progress
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
stream: S-0977
tags: [docs]
touches: [design/adrs/README.md]
---
# T-4137 Write the ADR: the operator works through flaiover, and each need for a shell is friction to record and remove

## Work

Waits for nothing. Every other document task links the ADR this task writes, so it comes first.

Write a new ADR with `flai adr new` and accept it, as criterion 1 asks. flai gives it its number and file name and writes `design/adrs/README.md`, the index. Base it on the operator's words of 2026-12-16 in the story's `### The operator's words`.

- **Decision.** What the operator does through flaiover is streamlined over time. Each need for direct shell access, the operator's own or one an agent sends them to, is friction to record and remove. Friction met in use is how the system is refined now. The goal is the lasting part.
- **What it does not do.** It removes no consent, permission, or host action that protects the operator. A step stays in a shell only for a reason a document gives, as turning `settings` on does by [ADR-0039](../../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md) and [ADR-0259](../../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md) § 6.
- **Context.** Name the decisions that argued it for their own case: ADR-0039, ADR-0040, ADR-0259, ADR-0381, and ADR-0383. Name ADR-0014, which records friction and does not yet count a trip to the shell. Name S-0975 and S-0976 as the example.
- **Consequences.** A new feature can be used from the dashboard, or its design says why not. A trip to the shell is an issue. `docs/operators/index.md` keeps one list of the steps that remain.
- It refines ADR-0014. Give it the topics `dashboard` and `conventions`.

## Done when

- The ADR is accepted, and `design/adrs/README.md` lists it.
- Its decision sentence states the principle, and its decision names what the principle does not remove.
- `flai check --strict` and the markdown lint pass on it.

## Notes
