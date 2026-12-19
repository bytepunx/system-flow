---
id: T-4311
type: task
nature: feature
title: Write the ADR, proposed, that fixes how an assisted template upgrade runs
status: done
parent: S-1015
owner: alex
created: 2026-12-19T19:41:50Z
updated: 2026-12-19T19:57:20Z
transitions:
  - to: ready
    at: 2026-12-19T19:54:11Z
    by: agent-S-1015
  - to: in-progress
    at: 2026-12-19T19:54:11Z
    by: agent-S-1015
  - to: done
    at: 2026-12-19T19:57:20Z
    by: agent-S-1015
stream: S-1015
tags: [cli, dashboard, template]
touches: [design/adrs/README.md, design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md]
usage:
  source: log
  seconds: 189
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 5350
      cache_read: 1643430
      cache_write: 53467
      cost: 0.8635
---
# T-4311 Write the ADR, proposed, that fixes how an assisted template upgrade runs

## Work

Write the ADR with `flai adr new`, status proposed, covering every criterion of S-1015 but the operator's answers: the upgrade's branch and worktree, the merge base and its fallback, the line classes with their colours and icons, the merger role and its host action, the session's state, the block actions, how a session finishes or is abandoned, and the commands and host methods the later stories build. Set out each choice in the story's Notes with its alternatives and the recommendation. It refines ADR-0015 and ADR-0207. It waits for no task: it is the first.

## Done when

A proposed ADR states each decision S-1015 asks for, with the story's seven choices set out and recommended, and the ADR index lists it.

## Notes
