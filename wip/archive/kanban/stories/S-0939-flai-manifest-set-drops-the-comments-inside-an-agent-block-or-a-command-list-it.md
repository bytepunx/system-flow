---
id: S-0939
type: story
nature: remediation
title: flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block
status: done
owner: alex
created: 2026-12-11T04:44:30Z
updated: 2026-12-11T08:42:43Z
transitions:
  - to: ready
    at: 2026-12-11T05:25:36Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T07:54:00Z
    by: agent-S-0939
  - to: review
    at: 2026-12-11T08:41:11Z
    by: system-flow
  - to: done
    at: 2026-12-11T08:42:43Z
    by: orchestrator
tags: [flai]
topics: [cli]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_list.go, flai/internal/manifest/projects.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest.go, docs/users/flai.md, docs/users/flai-reference.md, design/system/project-manifest.md, design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md, design/issues/summary.md, flai/internal/manifest/agent.go, flai/cmd/components_test.go, design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2095
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-11
      test_runs: 3
      work: 17
  models:
    - model: claude-opus-5-5
      input: 44
      output: 176
      cache_read: 5047402
      cache_write: 325295
      cost: 2.1382
  strategic:
    - kind: planner
      seconds: 177
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 18805
          cache_read: 4646158
          cache_write: 181759
          cost: 2.7596
    - kind: orchestrator
      seconds: 189
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 37
          output: 356
          cache_read: 1418736
          cache_write: 256197
          cost: 0.5799
        - model: claude-sonnet-5-5
          input: 6
          output: 49
          cache_read: 33139
          cache_write: 41309
          cost: 0.0628
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-11T04:44:30Z
  value: 2.5
  by: planner-S-0939
  at: 2026-12-11T05:23:41Z
forecast:
  duration: 1h15m
  delivery: 2026-12-11T09:21:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 2, behind S-0936."
  by: flai
  at: 2026-12-11T07:53:41Z
finalized:
  by: alex
  at: 2026-12-11T04:47:12Z
---
# S-0939 flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block

## Goal

This story remediates [I-0465](../../../design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md), "flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0465 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0465 is closed with `flai issue close I-0465 --reason` saying what fixed it

## Tasks
- T-3976 flai manifest set keeps the comments inside an agent block it writes again
- T-3977 flai manifest set keeps the layout and comments of a kluster command list it writes again
- T-3978 flai components config keeps the comments inside a components block it writes again
- T-3979 Say that flai manifest set keeps the comments inside an agent and a command, and close I-0465

## Notes

Cost of delay inputs set by flai from I-0465. time_lost_per_cycle 1m: 1m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T03:20:18Z, 0.1 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from the issue's instances: each of the three writers merges the block it writes with the lines it replaces, as S-0931's list merge in `flai/internal/manifest/settings_list.go` does for `tests` and `kluster.components`, in place of writing it whole. A key or argument whose value reads back as it was keeps its lines; a changed one keeps its comments; a removed one's comments stay where it was.

- The agent block (`planning.agent`, `analysis.agent`, `digest.agent`, `roles.<name>.agent`) gets a nested mapping merge, keyed by field, recursing into `config`, `roles`, and `image` (T-3976).
- A kluster command keeps its block or flow layout and its arguments' comments (T-3977).
- `componentsBlock`, used by `flai components config` and `flai subproject set`, writes its fields through the mapping merge (T-3978).

Touches, all files, no folder:

- `flai/internal/manifest/settings.go`, `settings_list.go`, `settings_test.go`: co-change with S-0931, which wrote the list merge, and the issue, which names `AgentBlock`, `componentsBlock`, and `settings_list.go`.
- `flai/internal/manifest/projects.go`: layout; `setProjectLines` and `entryKeyLines` give `componentsBlock` only the key's first line, which T-3978 widens to the old block.
- `flai/cmd/manifest.go`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `design/system/project-manifest.md`: co-change with S-0931; each says today that these comments are not kept.
- The I-0465 file and `design/issues/summary.md`: the second criterion, `flai issue close`.
- `flai touches suggest` also listed hub files such as `design/system/flai-cli.md` and `docs/operators/settings.md`; none is kept, since no setting, command, or flag is added.

Forecast: flai forecast gave 30m (164 s per unit of size over 81 remediation stories, times size 11). Raised to 1h15m: S-0931, the same kind of merge for two lists, was forecast 45m and took about 1h (3594 s), and this story adds a nested mapping merge, a command's layout, and a third writer, in four tasks in sequence.

Cost of delay: 2.50 USD a week, flai cod's figure from the 1m input flai set from I-0465, kept as it is. The defect costs a comment by hand per write, and one instance is recorded.

No `after`: the story reads nothing an open story writes; S-0931, whose merge it builds on, is accepted.

### Accepted by the orchestrator

- Verified: 3499dac8e558c1ccbddd11a16af3fe9264ceb0e2
- At: 2026-12-11T08:42:43Z

Verdict: pass. Both criteria are met at 3499dac8e558c1ccbddd11a16af3fe9264ceb0e2, where the close-out passed every tier.

- 1: flai/internal/manifest/settings_list.go, flai/internal/manifest/settings.go, flai/internal/manifest/agent.go, flai/internal/manifest/projects.go, flai/internal/manifest/settings_test.go, flai/cmd/components_test.go
- 2: design/issues/I-0465-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md, design/issues/summary.md
