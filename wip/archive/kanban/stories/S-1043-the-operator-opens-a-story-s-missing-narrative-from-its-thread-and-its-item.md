---
id: S-1043
type: story
nature: improvement
title: The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:00:55Z
updated: 2026-12-25T06:25:26Z
transitions:
  - to: ready
    at: 2026-12-24T16:28:20Z
    by: alex
  - to: in-progress
    at: 2026-12-24T23:24:47Z
    by: agent-S-1043
  - to: review
    at: 2026-12-25T01:53:43Z
    by: agent-S-1043
  - to: validate
    at: 2026-12-25T06:04:02Z
    by: flai
  - to: done
    at: 2026-12-25T06:25:26Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, workflow]
touches: [flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_streams_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flai/cmd/stream.go, docs/operators/index.md, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, flai/internal/hostapi/components.go, flai/internal/hostapi/components_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flai/cmd/stream_open_test.go, flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flai/internal/hostapi/guardreads_test.go, flai/cmd/accept_resolve.go, flai/internal/serve/kluster_checks.go, flai/internal/hostapi/writes_methods.go]
after: [S-1031, S-1032, S-1035]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 8949
  priced_by: harness
  turns:
    - day: 2026-12-24
      work: 17
    - day: 2026-12-25
      ceremony: 1
      work: 41
  subagents:
    - type: general-purpose
      runs: 7
      calls: 311
      cost: 17.7396
      last: 2026-12-25T01:25:52Z
  models:
    - model: claude-opus-5-5
      input: 772
      output: 202311
      cache_read: 43003459
      cache_write: 2225602
      cost: 24.6285
  strategic:
    - kind: planner
      seconds: 563
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 122
          output: 45491
          cache_read: 5289282
          cache_write: 200922
          cost: 3.5756
    - kind: orchestrator
      seconds: 181
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 75
          output: 563
          cache_read: 2394251
          cache_write: 293548
          cost: 1.0126
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 2h30m
  delivery: 2026-12-25T02:57:00Z
  basis: "Its own forecast of 2h30m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1036, S-1039, S-1041, S-0241 and S-1042."
  by: flai
  at: 2026-12-24T22:49:07Z
finalized:
  by: alex
  at: 2026-12-23T04:25:36Z
---
# S-1043 The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open

## Goal

A story whose start a crash cut short, or whose narrative is missing, cannot be closed out or rebased: flai serve's close-out and rebase-and-resolve answers tell the operator to run `flai stream open` on the host. That is part of [I-0491](../../../design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md). A host API method opens the narrative (`flai stream open`), and those answers, and the item page of a story in progress with no narrative, draw **Open the narrative**, followed to its outcome.

## Acceptance criteria

- [x] A host API write method, such as `stream.open`, opens or reopens a story's narrative as `flai stream open` does (`flai/cmd/stream.go`, `openStream`). It is registered beside the other stream writes (`streamSpecs` in `flai/internal/hostapi/writes_streams.go`), with the host action S-1030 decides, and refused for a story that is not in progress or in review.
- [x] The close-out's answers (`verifyPass.answer` in `flai/internal/serve/verifyjob.go`) and the rebase-and-resolve refusals (`resolveRefusal` and `rebase` in `flai/internal/serve/resolvejob.go`) that name `flai stream open` carry **Open the narrative**. The words a story's agent reads keep the command.
- [x] The other refusals TH-1582 group 3 gives this story (inventory rows A23, B21, B27, B28, B31, B60, B64, B65, B71, and B73 in `design/system/flaiover-dashboard.md`) carry **Open the narrative** where they name `flai stream open`: in `flai/internal/serve/forge.go`, `statejob.go`, `checks.go`, `checks_config.go`, `kluster.go`, and `kluster_requests.go`, in `flai/cmd/kluster.go`, and in the host API's `writes_describe.go`, `components.go`, and `kluster.go`.
- [x] The item page (`routes/items/[id]`) of a story in progress or in review with no narrative draws **Open the narrative** with S-1032's `Actions.svelte`, and shows the narrative once it is open.
- [x] Tests cover the method, refused and run; the answers' action; and the item page's button.
- [x] The operators guide's I-0491 row no longer names finishing a story's start. `docs/users/flai-reference.md` lists the method. I-0491 records that this step is done and stays open for its other steps.

## Tasks
- T-4439 A host API method opens or reopens a story's narrative, beside the other stream writes
- T-4440 The close-out's answers and the rebase-and-resolve refusals carry Open the narrative where they name flai stream open
- T-4441 The item page of a story with no narrative draws Open the narrative and shows it once open
- T-4442 The operators guide's I-0491 row drops finishing a story's start, the flai reference lists the method, and I-0491 records it
- T-4498 flai serve's other refusals for a story with no worktree carry Open the narrative: the forge push, the lane's rebase, the checks, and the kluster deploys
- T-4499 The host API's and flai kluster's refusals for a story with no worktree carry Open the narrative
- T-4500 flai stream open's refusal for a story moved to in-progress whose stream did not open carries Open the narrative

## Notes

One of the epic's proposed story 5.

### Planning

Revisited by planner-S-1043 on 2026-12-23. The four tasks stood; touches were added to three of them.

Revisited again by planner-E-0043 on 2026-12-23 for TH-1582, which the operator confirmed. Group 3 gives this story rows A23, B17, B19, B21, B27, B28, B31, B56, B60, B64, B65, B71, and B73. The plan covered B17 and B56. Criterion 3, tasks T-4498 and T-4499, their touches, and S-1035 in `after` were added for ten of the others. S-1033, S-1034, and S-1035 leave the `flai stream open` step of those rows to this story.

Revisited a third time by planner-S-1043 on 2026-12-23, against ADR-0402 as S-1030 put it in review:

- B19 had no task. T-4442 changes only `flai stream open`'s help in `flai/cmd/stream.go`, not the refusal at about line 100. T-4500 was added for it, and T-4442 now waits for T-4500 too.
- ADR-0402 § 2 builds a page notice's action in `flaiover/src/lib/actions.ts`, which S-1032 creates, so that no page writes the command again. T-4441 now touches it and its test.
- ADR-0402 § 5 gives `stream.open` the follow kind `answer`: it ends with its answer, so no `run.status` is needed.
- The method's host action is read from its spec when the action is served (ADR-0402 § 1). The inventory gives the step no host action yet, so T-4439 picks one beside the other stream writes.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/writes_streams.go`, `writes_streams_test.go` (new), `contract_test.go` | Declared. Criterion 1. Layout: `streamSpecs` holds the stream writes. D-0612 for `contract_test.go`. |
| `flai/internal/hostapi/writes_test.go` | Layout, added. Its `good` table holds every write method's params and command line, and its tests range over `Methods`. |
| `flaiover/src/lib/server/agent.ts` | Layout, added. `TestTheDashboardAsksForExactlyWhatFlaiOffers` in `contract_test.go` fails unless `REQUIRED_METHODS` lists the new method. |
| `flai/internal/serve/verifyjob.go`, `resolvejob.go`, and their tests | Declared. Criterion 2. `verifyPass.answer` names `flai stream open` at about line 428, for both a close-out and a rebase and resolve request, after `resolveRefusal`. `resolvejob.go` names no `flai stream open` today; it stays because the criterion names it. S-1029, S-1031, and S-1034 change these files too; a trial merge judges it. |
| `flai/internal/closeout/closeout.go`, `closeout_test.go` | Layout, added. `closeout.Answer` is what `verifyPass.answer` returns, and it needs an actions field to carry the action. |
| `flai/internal/actions/action.go`, `action_test.go` | Layout, added. S-1031 creates the action type there (ADR-0402 § 1); S-1033, S-1034, and S-1042 add their actions there too. |
| `flai/cmd/verify.go`, `verify_test.go` | Layout, added. `storyWorktree` refuses `flai verify` with `flai stream open` at about line 515 (B17), before flai serve is asked. The host API's `verify.run` runs `flai verify`, so this is the refusal the dashboard sees. |
| `flai/internal/serve/forge.go`, `statejob.go`, `checks.go`, `checks_config.go`, `kluster.go`, `kluster_requests.go`, and their tests | TH-1582 group 3, added. Criterion 3: rows A23, B60, B64, B65, B71, and B73, found by line. `checks_config.go` has no test file; `checks_test.go` covers it. S-1033 and S-1034 change these files first. |
| `flai/cmd/kluster.go`, `flai/internal/hostapi/writes_describe.go`, `components.go`, `kluster.go`, and their tests | TH-1582 group 3, added. Criterion 3: rows B21, B27, B28, and B31. S-1035 changes these files first. |
| `flai/cmd/stream.go`, `stream_open_test.go` | Layout, added. `docs/users/flai-reference.md` is generated from command help (TH-1588), so the method is named in `flai stream open`'s help (T-4442). Row B19's refusal is at about line 100 (T-4500). S-1035 changes both files first. |
| `flaiover/src/routes/items/[id]/+page.svelte`, `item.svelte.test.ts` | Declared. Criterion 4. Layout: the page derives the narrative from `item.stream`. |
| `flaiover/src/lib/actions.ts`, `actions.test.ts` | Design, added. ADR-0402 § 2 builds a page notice's action there. S-1032 creates both. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0491 file | Declared. Criterion 6. |
| `docs/users/flai.md` | Declared. Co-change, 45%: it describes `flai stream open` and a story's start. |
| `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md` | Co-change (14% each), added. The item page gains a button, a user-facing change. |
| `design/system/flai-cli.md` | Co-change (51%), added. Its `flai stream open` row and its host API table describe what changes. |

Not taken: `docs/operators/settings.md` (16%), since no setting changes. `flai/internal/hostapi/writes.go` (6%), since it only copies `streamSpecs` into the table. No folder touch.

Tasks in four layers: T-4439; then T-4440 and T-4441; then T-4498, T-4499, and T-4500, which use T-4440's constructor; then T-4442.

`after`:

- S-1031: this story reads its action type in `flai/internal/actions`, for the answers' action.
- S-1032: this story reads its `Actions.svelte`, `flaiover/src/lib/actions.ts`, and `/api/actions` route, for the item page's button.
- S-1035: this story reads how a flai command's refusal and the host API's own refusals carry their actions, for rows B19, B21, B27, B28, and B31.

Figures:

- Forecast 2h30m, raised from `flai forecast`'s 1h39m (size 50, from 6 criteria and 44 touches) and from the 2h15m it had before this revisit. T-4500 adds one more refusal and its test.
- Cost of delay: no value. Neither S-1043 nor E-0043 has inputs, so `flai cod` refuses. TH-1580 already asks the operator for `time_lost_per_cycle: 3h` on E-0043; the value follows once that is set, so this story asks nothing again.
- 2026-12-25T06:04:02Z: moved to validate: approved by alex at 2026-12-25T06:03:38Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
