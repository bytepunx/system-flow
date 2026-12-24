---
id: S-1045
type: story
nature: improvement
title: The operator starts a project's design system from the design page, through a host API method, in place of flai design init
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:01:45Z
updated: 2026-12-24T04:26:31Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, design]
touches: [flai/internal/hostapi/design.go, flai/internal/hostapi/design_test.go, flai/internal/hostapi/contract_test.go, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, docs/users/flai-reference.md, docs/users/flaiover.md, flai/cmd/design.go, flai/cmd/design_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, docs/users/flai.md, docs/operators/settings.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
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
      seconds: 69
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 19
          output: 149
          cache_read: 683338
          cache_write: 87312
          cost: 0.2893
forecast:
  duration: 1h
  delivery: 2026-12-25T12:37:00Z
  basis: "Its own forecast of 1h; 27th in the pull order with an in-progress limit of 2, behind S-1014, S-1031, S-1058, S-0241, S-1032, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1039, S-1040, S-1041, S-1042, S-1043 and S-1044."
  by: flai
  at: 2026-12-24T04:26:31Z
finalized:
  by: alex
  at: 2026-12-23T04:25:40Z
---
# S-1045 The operator starts a project's design system from the design page, through a host API method, in place of flai design init

## Goal

A project with no design system yet sees, on the design page, "run `flai design init`" on the host. A host API method runs it (`flai/cmd/design.go`), writing the starter tokens, stylesheet, and guidance on the main branch as the command does. The page draws **Start the design system**, follows the run, and shows the design system once it exists.

## Acceptance criteria

- [ ] A host API write method, such as `design.init`, does what `flai design init` does (`writeNewFiles`, `initStylesheet`, and `starterGuidance` in `flai/cmd/design.go`), committing as the dashboard's other writes do. It is registered beside the design reads in `flai/internal/hostapi/design.go`, with the host action S-1030 decides, and refused when the design system exists already.
- [ ] The design page (`routes/design`) draws **Start the design system** with S-1032's `Actions.svelte` where it named the command, and shows the design system once the run passes.
- [ ] Tests cover the method, refused and run, and the page's button.
- [ ] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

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
