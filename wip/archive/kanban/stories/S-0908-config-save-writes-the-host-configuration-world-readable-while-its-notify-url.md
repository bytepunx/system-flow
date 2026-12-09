---
id: S-0908
type: story
nature: improvement
title: config.Save writes the host configuration world-readable while its notify URL may carry a secret
status: done
owner: alex
created: 2026-12-09T00:06:18Z
updated: 2026-12-09T09:36:59Z
transitions:
  - to: ready
    at: 2026-12-09T05:09:04Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T05:10:13Z
    by: agent-S-0908
  - to: review
    at: 2026-12-09T05:36:19Z
    by: agent-S-0908
  - to: done
    at: 2026-12-09T09:36:59Z
    by: orchestrator
tags: []
topics: [security, configuration]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, docs/operators/settings.md, docs/users/flai.md, design/system/flai-cli.md, design/issues/I-0417-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1576
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 3
      work: 40
  models:
    - model: claude-opus-5-5
      input: 94
      output: 16687
      cache_read: 9688922
      cache_write: 263310
      cost: 4.3784
  strategic:
    - kind: planner
      seconds: 8
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 18
          output: 81
          cache_read: 1472471
          cache_write: 23210
          cost: 0.1023
        - model: claude-opus-5-5
          input: 49
          output: 1188
          cache_read: 3234129
          cache_write: 24862
          cost: 0.9216
    - kind: orchestrator
      seconds: 79
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 20
          output: 197
          cache_read: 1004311
          cache_write: 78742
          cost: 0.3645
        - model: claude-sonnet-5-5
          input: 10
          output: 862
          cache_read: 77057
          cache_write: 42606
          cost: 0.1008
    - kind: analyzer
      seconds: 85
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-09T00:06:18Z
  value: 7.5
  by: planner-S-0908
  at: 2026-12-09T05:05:46Z
forecast:
  duration: 19m
  delivery: 2026-12-09T06:40:00Z
  basis: "flai forecast: median 126 s per unit of size over 46 done medium-band improvement stories on claude-opus-5-5, times size 9 (2 criteria, 7 touches); 8th in the pull order behind S-0896, S-0241 and S-0901 to S-0907 at an in-progress limit of 3."
  by: planner-S-0908
  at: 2026-12-09T05:05:46Z
finalized:
  by: orchestrator
  at: 2026-12-09T05:08:39Z
---
# S-0908 config.Save writes the host configuration world-readable while its notify URL may carry a secret

## Goal

This story remediates [I-0417](../../../design/issues/I-0417-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md), "config.Save writes the host configuration world-readable while its notify URL may carry a secret", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0417 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0417 is closed with `flai issue close I-0417 --reason` saying what fixed it

## Tasks
- T-3830 config.Save writes the host configuration 0600, and Load narrows an existing group- or other-readable one
- T-3832 Say in the operator and user guides and in flai-cli.md that the host configuration is written 0600
- T-3834 Close I-0417 with what fixed it

## Notes

The analyzer found I-0417: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0417. time_lost_per_cycle 3m: 5m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-27T22:47:02Z, 11.1 days before this story).

Strategic usage carried over from I-0417: analyzer 1m25s, 1.4522 USD.

### Planning

Proposed solution, from I-0417's one instance: `config.Save` sets the temporary file to 0600 instead of 0644 before its rename, and `config.Load` narrows an existing configuration the user owns that is group- or other-readable to 0600, so a file written by an older flai does not stay readable until its next save. The folder's 0755 is left as it is, since it holds more than the configuration. Who else reads the file was checked: the dashboard container and agent containers run as the host's uid (`flai/cmd/dashboard_upgrade.go:53`, `flai/internal/harness/container.go:477`), and an agent container gets a configuration of its own under the cache, so 0600 breaks no reader.

Touches, all files, no folder:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/config/config.go` | design | I-0417 names `config.Save` in it; `Load` is beside it |
| `flai/internal/config/config_test.go` | co-change 66% | the tests that reproduce I-0417 |
| `docs/operators/settings.md` | co-change 50% | its `## flai configuration` describes the file |
| `docs/users/flai.md` | co-change 19% | its `## Configuration` describes the file |
| `design/system/flai-cli.md` | co-change 19% | describes `~/.flai/config.json` at its top |
| `design/issues/I-0417-…md`, `design/issues/summary.md` | layout | `flai issue close` rewrites both |

Left out from `flai touches suggest`: `flai/cmd/serve_actions.go` and its test, `flai/internal/hostapi/writes.go`, and the rest call `Save` or `Load` and need no change.

Figures:

- Forecast 19m, delivery 2026-12-09T06:40Z, kept as `flai forecast` gave it once the touches were written: the change is one constant, one narrowing in `Load`, three tests, and three sentences of documentation, which fits the median. Before the touches it gave 2m on size 2, which undercounted the documents.
- Cost of delay 7.50 USD a week, kept as `flai cod` gave it from flai's input of 3m lost per 168h cycle at 150 USD an hour. The issue records no occurrence; the figure is the input's, not a measured loss.
- Topics `security` and `configuration` added, since the story is about a secret on the host's configuration.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 2826aca8836bc6485226aa6d5fa5aa5fcd1e623c
- At: 2026-12-09T09:36:59Z

Verdict: Both acceptance criteria are met at commit 2826aca8836bc6485226aa6d5fa5aa5fcd1e623c, and its close-out passed.
- 1: flai/internal/config/config.go, flai/internal/config/config_test.go, design/system/flai-cli.md, docs/operators/settings.md, docs/users/flai.md
- 2: design/issues/I-0417-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md, design/issues/summary.md
