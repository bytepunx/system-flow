---
id: S-0894
type: story
nature: improvement
title: "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names"
status: done
owner: alex
created: 2026-12-08T08:46:53Z
updated: 2026-12-08T11:31:54Z
transitions:
  - to: ready
    at: 2026-12-08T09:05:05Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-08T10:41:02Z
    by: agent-S-0894
  - to: review
    at: 2026-12-08T11:30:21Z
    by: agent-S-0894
  - to: done
    at: 2026-12-08T11:31:54Z
    by: orchestrator
tags: [flai]
topics: [checks, configuration]
touches: [flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/agents_launch.go, design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/update.md, design/issues/I-0450-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2968
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 2
      work: 72
  models:
    - model: claude-opus-5-5
      input: 222
      output: 40748
      cache_read: 21026750
      cache_write: 559958
      cost: 8.7021
  strategic:
    - kind: planner
      seconds: 146
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 43
          output: 1290
          cache_read: 2626306
          cache_write: 81864
          cost: 0.1847
        - model: claude-opus-5-5
          input: 38
          output: 11142
          cache_read: 2505138
          cache_write: 120878
          cost: 1.691
    - kind: orchestrator
      seconds: 125
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 322
          cache_read: 1511554
          cache_write: 143335
          cost: 0.5503
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-08T08:46:53Z
  value: 25
  by: planner-S-0894
  at: 2026-12-08T09:02:41Z
forecast:
  duration: 1h
  delivery: 2026-12-08T11:36:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0889, S-0890 and S-0892."
  by: flai
  at: 2026-12-08T10:23:32Z
finalized:
  by: orchestrator
  at: 2026-12-08T09:04:00Z
---
# S-0894 flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names

## Goal

This story remediates [I-0450](../../../design/issues/I-0450-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md), "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0450 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0450 is closed with `flai issue close I-0450 --reason` saying what fixed it

## Tasks
- T-3782 flai serve opens one thread per served project with checks on while the host holds a host-wide checks list, and resolves it once the keys are gone
- T-3783 Say in the design and the operator docs that flai serve opens a thread per project while a host-wide checks list is held, and close I-0450

## Notes

Cost of delay inputs set by flai from I-0450. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T07:41:49Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from I-0450's one instance and [ADR-0341](../../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md) §4, which is accepted and decides what is missing. Build the per-project thread after the pattern of ADR-0332's login thread (`flai/internal/serve/budget_thread.go`, `noteLoginThreads`), called from the launcher's look in `flai/internal/serve/agents_launch.go`. That look already reads the host configuration again at every call: `Options.Checks` gives `Enabled` and `Refused`. So the look meets §4's "whenever it reads the host configuration again" by journalling the warning each time it opens a thread, never on every look. The thread names the commands as `HostWideRefusal` words them: `move --to <root>` and `clear --host-wide` (D-0715). S-0886's start-up line stays.

Tasks, in two layers:

1. T-3782 builds the thread, its resolution, and the tests.
2. T-3783 writes the design and the docs, and closes I-0450. It waits for T-3782, whose behaviour it describes and whose fix the close names.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/checks_thread.go`, `flai/internal/serve/checks_thread_test.go` | layout: a new pass beside `budget_thread.go` and its test |
| `flai/internal/serve/agents_launch.go` | layout: the launcher's look, which calls `noteLoginThreads`; co-change start path for `flai touches suggest` |
| `design/system/flai-cli.md` | design: the `flai serve checks` row names S-0886's start-up line; co-change 15% |
| `docs/operators/index.md` | design: the paragraph **A host-wide list from an older flai.**; co-change 11% |
| `docs/operators/runbooks/update.md` | design: step 7 names `flai serve`'s start warning |
| `design/issues/I-0450-…md`, `design/issues/summary.md` | criterion 2: `flai issue close` writes both |

The story declared no touches, so `flai touches suggest` ran from `flai/cmd/serve.go`, `budget_thread.go`, and `agents_launch.go`. Its list includes `flai/internal/serve/serve.go` (40%), `flai/cmd/serve_actions.go` and its test (28 to 30%), `flai/cmd/serve_test.go` (28%), and `flai/internal/config/config.go` (19%). I left them out: `serve.go` already hands `Options` to the launcher, the start-up warning in `flai/cmd/serve.go` stays as it is, and `config.ChecksConfig.HostWideHeld` and `HostWideRefusal` exist already.

No folder touches. No `after`: S-0886, whose start-up line and refusal text this story reads, is done.

Figures:

- Forecast 1h, raised from `flai forecast`'s 21m (125 s a unit × size 10). The story adds one new serve pass with six tested behaviours, three doc edits, and an issue close. Its close-out runs flai's integration and smoke tiers, about 10m alone on S-0886. Delivery is `flai forecast`'s 2026-12-08T11:26Z, 6th in the pull order, moved later by the extra 39m.
- Cost of delay value 25 USD a week, as `flai cod` works it from the operator's input. The 10m lost per cycle is one dashboard-only operator learning of the list only at a refused checks run. Nothing argues for another figure.

### Accepted by the orchestrator

- Verified: 9f197f8bb09251ecf86cda20155e7423c8780b5f
- At: 2026-12-08T11:31:54Z

Verdict: pass. Close-out passed every step at 9f197f8, integration and smoke included; the diff meets both criteria.
- 1: flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/agents_launch.go, design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/update.md
- 2: design/issues/I-0450-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md, design/issues/summary.md
