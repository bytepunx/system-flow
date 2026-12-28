---
id: S-1042
type: story
nature: improvement
title: The operator pushes a story's branch to the forge from its thread and its review page, through a host API method, in place of flai forge push
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:00:26Z
updated: 2026-12-25T23:02:42Z
transitions:
  - to: ready
    at: 2026-12-24T16:28:18Z
    by: alex
  - to: in-progress
    at: 2026-12-24T23:14:22Z
    by: agent-S-1042
  - to: review
    at: 2026-12-25T01:15:35Z
    by: agent-S-1042
  - to: validate
    at: 2026-12-25T06:03:47Z
    by: flai
  - to: in-progress
    at: 2026-12-25T06:03:51Z
    by: flai
  - to: review
    at: 2026-12-25T07:17:05Z
    by: agent-S-1042
  - to: validate
    at: 2026-12-25T22:44:39Z
    by: flai
  - to: done
    at: 2026-12-25T23:02:42Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, acceptance]
touches: [flai/internal/hostapi/forge_push.go, flai/internal/hostapi/forge_push_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, docs/users/flai-reference.md, docs/users/flaiover.md, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, design/components/flaiover/src/lib/components/ForgeStatus.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/api/items/[id]/forge/+server.ts", flai/cmd/forge.go, design/system/flaiover-dashboard.md, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, docs/operators/index.md, design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/summary.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12973
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 1
      work: 42
    - day: 2026-12-25
      ceremony: 11
      test_runs: 1
      work: 160
  subagents:
    - type: general-purpose
      runs: 5
      calls: 131
      cost: 3.97
      last: 2026-12-25T00:28:45Z
  models:
    - model: claude-opus-5-5
      input: 7407
      output: 160287
      cache_read: 58093735
      cache_write: 1564509
      cost: 25.2069
  strategic:
    - kind: planner
      seconds: 329
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 74
          output: 24287
          cache_read: 3166593
          cache_write: 101048
          cost: 1.9277
    - kind: orchestrator
      seconds: 85
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 25
          output: 194
          cache_read: 732522
          cache_write: 122150
          cost: 0.3207
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h30m
  delivery: 2026-12-25T00:50:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1036, S-1039, S-1041 and S-0241."
  by: flai
  at: 2026-12-24T22:49:07Z
finalized:
  by: alex
  at: 2026-12-23T04:25:32Z
---
# S-1042 The operator pushes a story's branch to the forge from its thread and its review page, through a host API method, in place of flai forge push

## Goal

Under pull-request acceptance, when a story's branch must be pushed to the forge again, flai serve's thread tells the operator to run `flai forge push` on the host. A host API method pushes it (`serve.PushStory` in `flai/internal/serve/forge.go`), behind the `forge` host action. The thread and the review page's forge status draw **Push to the forge**, followed by the pull request's status that flai serve already reads (ADR-0167).

## Acceptance criteria

- [x] A host API write method, such as `forge.push`, pushes a story's branch as `flai forge push` does (`flai/cmd/forge.go`, `serve.PushStory`). It is registered with the `forge` host action, or the one S-1030 decides, and refused while it is off or the project does not use pull-request acceptance.
- [x] The forge threads (`flai/internal/serve/forge.go`, about lines 223 and 286) carry **Push to the forge** for their story. The operator's words name no command.
- [x] The review page's forge status (`ForgeStatus.svelte`) draws **Push to the forge** with S-1032's `Actions.svelte` where a push is due, and follows the pull request's status after it.
- [x] Tests cover the method, refused and run; the thread's action; and the button.
- [x] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4435 A host API method pushes a story's branch to the forge, behind the forge host action
- T-4436 The forge threads carry Push to the forge in place of flai forge push
- T-4437 The review page's forge status draws Push to the forge and follows the pull request after it
- T-4438 The flai reference lists the forge push method and the dashboard guide its button
- T-4480 forge.status answers the story's push state beside its pull request, so the dashboard can tell when a push is due

## Notes

One of the epic's proposed story 5. S-1034 gives the same threads their **Turn on forge** and **Accept** actions; this story adds the push.

### Planning

Revisited by planner-S-1042 on 2026-12-23. Plan thread: the one opened on S-1042 that day.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/forge_push.go`, `forge_push_test.go` (new), `writes_methods.go`, `contract_test.go` | Declared. Criterion 1. A write spec's `build` runs `flai forge push`; `forgeAcceptance` (`writes_spec.go`) already judges pull-request acceptance for `accept.run`. |
| `flai/internal/serve/forge.go` and its test | Declared. Criterion 2. The failure thread is `failureText` and `settle`; lines 223 and 286 are push reasons, which the thread quotes. S-1034 changes the same texts; a trial merge judges it. |
| `flai/internal/actions/action.go` and its test | Layout. S-1031 creates the action type there, and S-1033 and S-1034 each add their actions to it, so T-4436 likely adds **Push to the forge** there too. |
| `flai/internal/hostapi/reads.go` and its test | Layout. `forge.status` answers only the pull request today, and a story never pushed has none, so the page cannot tell when a push is due without the push state (T-4480). `serve` imports `hostapi`, so the read stays in `hostapi`. |
| `flaiover/src/lib/components/ForgeStatus.svelte` and its test | Declared. Criterion 3. |
| `design/components/flaiover/src/lib/components/ForgeStatus.examples.json` | Layout. ForgeStatus takes a new prop, and `flai check` reports `components.examples`. |
| `flaiover/src/lib/components/Review.svelte` and its test | Layout. The review page (`/review/[id]`) draws ForgeStatus from `/api/items/[id]/forge`, and passes it the push state. |
| `flaiover/src/routes/api/items/[id]/forge/+server.ts` | Layout. Its comment gives the answer's shape, which gains `push`. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | Declared. Criterion 5. |
| `flai/cmd/forge.go` | Layout. `docs/users/flai-reference.md` is generated from the command help (`make flai-reference`), so the method is listed in `flai forge push`'s help. |
| `design/system/flaiover-dashboard.md` | Design. Its route table gives `forge.status`'s answer, and the review page's forge status changes. |

Not taken: `docs/users/flai.md` (38%) and `design/system/flai-cli.md` (34%). Their co-change comes through `writes_methods.go`, which every host method changes, not through the forge. `flaiover/src/routes/items/[id]/+page.svelte` also draws ForgeStatus, but the new prop is optional, so it stays as it is. No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the review page's button.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 50m (size 25: 5 criteria, 20 touches). The push state crosses the `serve` and `hostapi` import boundary, and ForgeStatus and Review take a new prop with its examples, beyond what the size counts.
- Cost of delay: no value. `flai cod` refuses: neither S-1042 nor E-0043 has inputs. TH-1580 on E-0043 asks the operator for `time_lost_per_cycle: 3h` on the epic; the value is written once it is set.
- 2026-12-25T06:03:47Z: moved to validate: approved by alex at 2026-12-25T05:58:23Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-25T06:03:51Z: moved to in-progress: state job S-1042-20261225T060349Z on entering validate: the rebase stopped on conflicts in flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts: the rebase of story/S-1042 onto main stopped on conflicts in flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1042.state.log
- 2026-12-25T22:44:39Z: moved to validate: approved by alex at 2026-12-25T22:43:59Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
