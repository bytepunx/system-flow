---
id: T-3950
type: task
nature: remediation
title: Give sort its separator as an argument of its own in agent-image.sh
status: done
parent: S-0930
owner: alex
created: 2026-12-11T02:23:19Z
updated: 2026-12-11T02:23:58Z
transitions:
  - to: ready
    at: 2026-12-11T02:23:30Z
    by: agent-S-0930
  - to: in-progress
    at: 2026-12-11T02:23:30Z
    by: agent-S-0930
  - to: done
    at: 2026-12-11T02:23:58Z
    by: agent-S-0930
stream: S-0930
tags: []
touches: [scripts/agent-image.sh, scripts/agent-image-test.sh]
usage:
  source: log
  seconds: 28
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 2639
      cache_read: 603106
      cache_write: 61944
      cost: 0.669
---
# T-3950 Give sort its separator as an argument of its own in agent-image.sh

## Work

Write `sort -t = -k1,1` in both places in `scripts/agent-image.sh`. Make `scripts/agent-image-test.sh` fail on any host when the script gives `sort` the form uutils refuses. Look through `scripts/` and `template/` for other forms uutils refuses. It waits for no task.

## Done when

`scripts/agent-image-test.sh` passes on this host and in `ubuntu:26.04`, fails with the script as `main` has it, and the recipes of this tree's images are the same before and after.

## Notes
