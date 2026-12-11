---
id: S-0930
type: story
nature: remediation
title: "agent-image.sh fails on Ubuntu 26.04, whose sort reads -t= as an empty separator, so the system-flow check workflow stays red"
status: done
owner: alex
created: 2026-12-11T02:20:06Z
updated: 2026-12-11T02:34:46Z
transitions:
  - to: ready
    at: 2026-12-11T02:22:36Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T02:22:41Z
    by: agent-S-0930
  - to: review
    at: 2026-12-11T02:25:13Z
    by: agent-S-0930
  - to: done
    at: 2026-12-11T02:34:46Z
    by: alex
tags: [scripts]
topics: [testing]
touches: [scripts/agent-image.sh, scripts/agent-image-test.sh]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 155
  priced_by: harness
  turns:
    - day: 2026-12-11
      work: 12
  models:
    - model: claude-opus-5-5
      input: 30
      output: 9066
      cache_read: 2072065
      cache_write: 212818
      cost: 2.2984
  strategic:
    - kind: orchestrator
      seconds: 36
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 88
          cache_read: 338527
          cache_write: 75946
          cost: 0.1425
        - model: claude-sonnet-5-5
          input: 4
          output: 29
          cache_read: 13478
          cache_write: 30315
          cost: 0.037
---
# S-0930 agent-image.sh fails on Ubuntu 26.04, whose sort reads -t= as an empty separator, so the system-flow check workflow stays red

## Goal

The `system-flow check` workflow is green on main. GitHub's `ubuntu-latest` runner is Ubuntu 26.04, whose `sort` is the uutils one, and it refuses `sort -t=`, so `scripts/agent-image.sh` exits 2 and the smoke tier fails. The operator asked on 2026-12-11 for every check to be green.

## Acceptance criteria

- [x] `scripts/agent-image.sh` gives `sort` its separator as an argument of its own (`sort -t = -k1,1`), in both places, and no other script under `scripts/` or in `template/` uses a form uutils refuses
- [x] `scripts/agent-image-test.sh` passes in an `ubuntu:26.04` container and on this host
- [x] The recipes the script computes are unchanged

## Tasks
- T-3950 Give sort its separator as an argument of its own in agent-image.sh

## Notes

Evidence: GitHub Actions run 48696419049 at `6f03c5056`, on the image `ubuntu-26.04`: `sort: separator must be exactly one character long: ''`. In `ubuntu:26.04`, `sort --version` says `sort (uutils coreutils) 0.10.0`; `sort -t= -k1,1` exits 2 and `sort -t = -k1,1` works, as it does with GNU and BSD sort. The two lines are `scripts/agent-image.sh:93` and `:203`. The failure was hidden until now: the smoke tier stopped before it, at `flai check --strict`'s `threads.archived` warnings.

Tried on a scratch clone with only that change: `template-test`, `ci-pins`, `ci-pins-test`, `agent-container-test`, `agent-image-test`, `agent-image-digests-test`, `flai-build-stamp-test`, and `ci-pins-release-key-test` pass in `ubuntu:26.04`.
