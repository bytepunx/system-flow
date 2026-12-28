---
id: S-1045
type: story
nature: improvement
title: The operator starts a project's design system from the design page, through a host API method, in place of flai design init
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:01:45Z
updated: 2026-12-28T18:55:28Z
transitions:
  - to: ready
    at: 2026-12-24T22:33:55Z
    by: alex
  - to: in-progress
    at: 2026-12-25T00:53:26Z
    by: agent-S-1045
  - to: review
    at: 2026-12-25T03:48:39Z
    by: agent-S-1045
  - to: validate
    at: 2026-12-25T06:25:52Z
    by: flai
  - to: in-progress
    at: 2026-12-25T06:25:54Z
    by: flai
  - to: review
    at: 2026-12-25T06:46:37Z
    by: agent-S-1045
  - to: validate
    at: 2026-12-25T23:03:11Z
    by: flai
  - to: in-progress
    at: 2026-12-25T23:03:14Z
    by: flai
  - to: review
    at: 2026-12-25T23:49:46Z
    by: agent-S-1045
  - to: validate
    at: 2026-12-28T18:54:22Z
    by: flai
  - to: done
    at: 2026-12-28T18:55:28Z
    by: alex
blocked:
  - from: 2026-12-25T02:49:54Z
    until: 2026-12-25T03:30:16Z
    reason: awaiting the operator on TH-1643
tags: [cli, dashboard]
topics: [dashboard, design]
touches: [flai/internal/hostapi/design.go, flai/internal/hostapi/design_test.go, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, docs/users/flai-reference.md, docs/users/flaiover.md, flai/cmd/design.go, flai/cmd/design_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, docs/users/flai.md, docs/operators/settings.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, flai/cmd/subproject.go, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, design/issues/summary.md, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go, docs/operators/index.md, design/issues/I-0544-flaiover-s-whole-suite-close-out-fails-at-random-in-save-test-ts-with-500-where.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12129
  priced_by: harness
  turns:
    - day: 2026-12-25
      ceremony: 11
      test_runs: 2
      work: 191
  subagents:
    - type: general-purpose
      runs: 4
      calls: 121
      cost: 4.5698
      last: 2026-12-25T01:59:12Z
  models:
    - model: claude-opus-5-5
      input: 2429
      output: 135135
      cache_read: 46449577
      cache_write: 1533551
      cost: 22.4034
  strategic:
    - kind: planner
      seconds: 169
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 15762
          cache_read: 1882909
          cache_write: 89749
          cost: 1.41
    - kind: orchestrator
      seconds: 73
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 19
          output: 149
          cache_read: 683338
          cache_write: 87312
          cost: 0.2893
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h
  delivery: 2026-12-25T02:05:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1042, S-1043, S-1044 and S-0241."
  by: flai
  at: 2026-12-24T23:52:46Z
finalized:
  by: alex
  at: 2026-12-23T04:25:40Z
---
# S-1045 The operator starts a project's design system from the design page, through a host API method, in place of flai design init

## Goal

A project with no design system yet sees, on the design page, "run `flai design init`" on the host. A host API method runs it (`flai/cmd/design.go`), writing the starter tokens, stylesheet, and guidance on the main branch as the command does. The page draws **Start the design system**, follows the run, and shows the design system once it exists.

## Acceptance criteria

- [x] A host API write method, such as `design.init`, does what `flai design init` does (`writeNewFiles`, `initStylesheet`, and `starterGuidance` in `flai/cmd/design.go`), committing as the dashboard's other writes do. It is registered beside the design reads in `flai/internal/hostapi/design.go`, with the host action S-1030 decides, and refused when the design system exists already.
- [x] The design page (`routes/design`) draws **Start the design system** with S-1032's `Actions.svelte` where it named the command, and shows the design system once the run passes.
- [x] Tests cover the method, refused and run, and the page's button.
- [x] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4446 A host API method starts the design system as flai design init does, refused when one exists
- T-4447 The design page draws Start the design system and shows it once the run passes
- T-4448 The flai reference lists the design init method and the dashboard guide its button
- T-4481 flai design init commits what it writes with --autocommit and --trailer, as the dashboard's other writes do

## Notes

One of the epic's proposed story 5. S-1030 may keep this step in a shell, as the epic left it open; if so, this draft is dropped.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/design.go`, `design_test.go`, `contract_test.go` | Declared. Criterion 1. D-0612 for `contract_test.go`. |
| `flaiover/src/routes/design/+page.svelte`, `design.svelte.test.ts` | Declared. Criterion 2. S-1038 changes the same page; a trial merge judges it. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | Declared. Criterion 4. |
| `flai/cmd/design.go`, `flai/cmd/design_test.go` | Layout. The host API runs flai commands with `build`'s arguments (`writes_spec.go`), and `flai design init` commits nothing. It needs `--autocommit` and `--trailer`, as `flai adr new` has them (T-4481). |
| `flai/internal/hostapi/writes_methods.go` | Layout. The write specs are merged there; `designMethods` in `design.go` holds reads only. |
| `flai/internal/hostapi/writes_test.go` | Layout. Its tables of every write method's arguments and bad params cover each new method. |
| `flaiover/src/lib/server/agent.ts` | Layout. `REQUIRED_METHODS` and its release table list each host method the dashboard calls; the contract test reads it. |
| `docs/users/flai.md` | Co-change, 38%, and layout: about line 1894 says `flai design init` commits nothing. |
| `docs/operators/settings.md` | Layout. `scripts/flai-reference.sh` writes its flag index with the reference, and init gains two flags. |
| `design/system/flai-cli.md` | Co-change, 33%. About line 685 lists `design.get` and `design.proposals` as the design's host methods. |
| `design/system/flaiover-dashboard.md` | Co-change, 36%. The `/design` row says "with `flai design init`", and S-1030's inventory row C39 is this page's command. |

Not taken: `flai/internal/designsystem`, whose `no_token_file` words name the command for `flai design show` too. No folder touch.

`after`:

- S-1031: this story reads its run record, which follows a method with no status of its own.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the design page's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 24m and the earlier 45m. T-4481 adds a commit to `flai design init` before the method can commit, and the touches grew from 7 to 16. S-1044, a like method and page, stands at 1h.
- Cost of delay: no value. `flai cod` refuses, since neither S-1045 nor E-0043 has inputs. TH-1580 already asks the operator for `time_lost_per_cycle: 3h` on E-0043.
- 2026-12-25T06:25:52Z: moved to validate: approved by alex at 2026-12-25T06:03:51Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-25T06:25:54Z: moved to in-progress: state job S-1045-20261225T062553Z on entering validate: the rebase stopped on conflicts in flai/internal/hostapi/action_spec.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts: the rebase of story/S-1045 onto main stopped on conflicts in flai/internal/hostapi/action_spec.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1045.state.log
- 2026-12-25T23:03:11Z: moved to validate: approved by alex at 2026-12-25T22:44:36Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-25T23:03:14Z: moved to in-progress: state job S-1045-20261225T230312Z on entering validate: the rebase stopped on conflicts in flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts: the rebase of story/S-1045 onto main stopped on conflicts in flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1045.state.log
- 2026-12-28T18:54:22Z: moved to validate: approved by alex at 2026-12-28T18:53:28Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
