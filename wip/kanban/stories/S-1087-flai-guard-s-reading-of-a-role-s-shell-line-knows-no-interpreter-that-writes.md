---
id: S-1087
type: story
nature: improvement
title: flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link
status: backlog
owner: alex
created: 2026-12-30T05:57:32Z
updated: 2026-12-30T06:08:08Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: analyzer
      seconds: 160
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 15
          output: 11030
          cache_read: 1285545
          cache_write: 56023
          cost: 1.5949
        - model: claude-haiku-5-5
          input: 60
          output: 20849
          cache_read: 3341375
          cache_write: 77255
          cost: 0.2045
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: orchestrator
    at: 2026-12-30T06:07:45Z
finalized:
  by: alex
  at: 2026-12-30T06:08:08Z
---
# S-1087 flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Goal

This story remediates [I-0479](../../../design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md), "flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link", which the analyses in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md), [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) and [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0479 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0479 is closed with `flai issue close I-0479 --reason` saying what fixed it

## Tasks
- T-4669 Decide in an ADR how flai guard judges an interpreter's code, the programs that write, env -S, and a path under the temporary folder
- T-4670 flai guard reads env -S's string as the command it runs, a script given to fish, tcsh, or csh, and a program behind more wrappers
- T-4671 flai guard resolves a path's links before it takes it as one under the temporary folder, and judges a link made there by what it leads to

## Notes

The analyzer found I-0479: the analyses the goal links give its evidence.

Strategic usage carried over from I-0479: analyzer 2m40s, 1.7994 USD.
