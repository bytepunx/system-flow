---
id: T-3868
type: task
nature: remediation
title: Record the narratives lock, the notice-log lock, and the acceptance's temporary-file exclusion in an ADR and the design, and close I-0391
status: backlog
parent: S-0902
owner: alex
created: 2026-12-09T05:07:12Z
updated: 2026-12-09T05:07:12Z
transitions: []
stream: S-0902
tags: [design, issues]
touches: [design/system/agent-narrative.md, design/system/flai-cli.md, design/issues/I-0391-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md, design/issues/summary.md]
after: [T-3852, T-3862, T-3864]
---
# T-3868 Record the narratives lock, the notice-log lock, and the acceptance's temporary-file exclusion in an ADR and the design, and close I-0391

## Work

Write one ADR beside ADR-0184 (the items lock) and ADR-0306 (the board lock): every read-then-save of a narrative and every write of `wip/agents/index.md` holds `.flai-cache/narratives.lock`; the notice log holds `.flai-cache/edits.lock`; docedit writes through `atomicfile`; and an acceptance's `git add -A` leaves out atomicfile's temporary files rather than taking a lock, since no lock covers every writer. Say in `design/system/agent-narrative.md`, under `## Files`, that narrative and index writes hold the narratives lock, and in `design/system/flai-cli.md`, where `.flai-cache/edits.jsonl` is named under `### The events wait_for_events and inbox report`, that its writes hold its lock. Then close I-0391 with `flai issue close I-0391 --reason` naming the three fixes and their tasks, which updates `design/issues/summary.md`.

Waits for T-3852, T-3862, and T-3864: it records what they built, with the lock names and the pattern they settled on.

## Done when

- [ ] An ADR records the narratives lock, the notice-log lock, docedit's sync, and the acceptance's exclusion, and `flai check --strict` passes on it.
- [ ] `design/system/agent-narrative.md` and `design/system/flai-cli.md` say which lock each write holds.
- [ ] I-0391 is closed with `flai issue close I-0391 --reason` saying what fixed it, and `design/issues/summary.md` no longer lists it open.

## Notes
