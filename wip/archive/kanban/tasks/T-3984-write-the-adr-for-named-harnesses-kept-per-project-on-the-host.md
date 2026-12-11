---
id: T-3984
type: task
nature: feature
title: Write the ADR for named harnesses kept per project on the host
status: done
parent: S-0943
owner: alex
created: 2026-12-11T19:11:43Z
updated: 2026-12-11T20:21:47Z
transitions:
  - to: ready
    at: 2026-12-11T20:21:31Z
    by: agent-S-0943
  - to: in-progress
    at: 2026-12-11T20:21:32Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T20:21:47Z
    by: agent-S-0943
stream: S-0943
tags: [cli]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 5826
      cache_read: 799775
      cache_write: 37099
      cost: 0.4946
---
# T-3984 Write the ADR for named harnesses kept per project on the host

## Work

Write an ADR with `flai adr new` that decides the named harness: an operator-given name (spaces and capitals allowed), its adapter type, `enabled`, and its type's settings; kept per project in the host configuration's `agent.projects.<root>.harnesses`; a configuration keyed by type read as harnesses of the same names; `Claude Code (Default)` listed for every served project, reading the host-wide `agent.harnesses.claude-code` until the project sets its own; and which harness cannot be removed. Cite ADR-0261, whose per-project overlay it extends. The code tasks wait for it because they implement what it decides.

## Done when

The ADR is written, accepted in the story's branch, and indexed in `design/adrs/README.md`, and it answers each point above.

## Notes
