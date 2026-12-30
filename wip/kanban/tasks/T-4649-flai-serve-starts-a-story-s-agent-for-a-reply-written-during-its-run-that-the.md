---
id: T-4649
type: task
nature: remediation
title: flai serve starts a story's agent for a reply written during its run that the run ended without reading
status: done
parent: S-1081
owner: alex
created: 2026-12-29T22:00:51Z
updated: 2026-12-30T04:51:52Z
transitions:
  - to: ready
    at: 2026-12-30T04:51:25Z
    by: agent-S-1081
  - to: in-progress
    at: 2026-12-30T04:51:26Z
    by: agent-S-1081
  - to: done
    at: 2026-12-30T04:51:52Z
    by: agent-S-1081
stream: S-1081
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go]
after: [T-4647]
usage:
  source: log
  seconds: 26
  estimated: true
  priced_by: estimate
  models: []
---
# T-4649 flai serve starts a story's agent for a reply written during its run that the run ended without reading

## Work

`replyStarts` in `flai/internal/serve/agents_restart.go` passes over a reply written before the run's end, less a second (`sinceEnd`). Have it ask T-4647's rule instead: it passes over a reply only when the run had read it. Keep every other condition: a story in progress, no block an agent or the operator wrote, a run that has ended and that the operator did not stop, `resume` first for the answer the run ended asking for, and one start per reply, told the newest.

Leave `sinceEnd` in `agents_activity.go` as it is. Messages between stories use it too, and this story does not change them.

A run that failed with a reply unread is then started for the reply, in its session, before an automatic restart is spent on it. Check the order of the starters in the launcher's look, and cover it.

S-1067 changes `agents_restart.go` too. Sync first if it has landed.

It waits for T-4647, whose rule it calls.

## Done when

- A test writes a reply while the story's agent runs, ends the run with no look since, and sees the agent started once, in that run's session, told the thread and who replied. The next look starts nothing more, and no automatic restart is counted.
- With a look during the run after the reply, nothing starts for it.
- A reply written after the run's end starts the agent whatever the last look says, as today.
- The failure cases are covered: no cursor and a damaged one start it once, a run that failed with the reply unread starts once and not twice, and a run the operator stopped, a story blocked by hand, a story in review, and a thread resolved meanwhile start nothing.
- `scripts/flai-test.sh` passes for `internal/serve`.

## Notes
