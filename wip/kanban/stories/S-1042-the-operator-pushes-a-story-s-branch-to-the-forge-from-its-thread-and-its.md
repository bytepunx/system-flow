---
id: S-1042
type: story
nature: improvement
title: The operator pushes a story's branch to the forge from its thread and its review page, through a host API method, in place of flai forge push
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:00:26Z
updated: 2026-12-23T04:25:32Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, acceptance]
touches: [flai/internal/hostapi/forge_push.go, flai/internal/hostapi/forge_push_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, docs/users/flai-reference.md, docs/users/flaiover.md]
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
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 24
          cache_read: 107006
          cache_write: 14806
          cost: 0.0456
forecast:
  duration: 1h
  delivery: 2026-12-25T19:43:00Z
  basis: "Raised from flai forecast's 30m: a host method refused under local acceptance, a thread action, a review page button that follows the pull request, and docs."
  by: system-flow
  at: 2026-12-23T04:12:32Z
finalized:
  by: alex
  at: 2026-12-23T04:25:32Z
---
# S-1042 The operator pushes a story's branch to the forge from its thread and its review page, through a host API method, in place of flai forge push

## Goal

Under pull-request acceptance, when a story's branch must be pushed to the forge again, flai serve's thread tells the operator to run `flai forge push` on the host. A host API method pushes it (`serve.PushStory` in `flai/internal/serve/forge.go`), behind the `forge` host action. The thread and the review page's forge status draw **Push to the forge**, followed by the pull request's status that flai serve already reads (ADR-0167).

## Acceptance criteria

- [ ] A host API write method, such as `forge.push`, pushes a story's branch as `flai forge push` does (`flai/cmd/forge.go`, `serve.PushStory`). It is registered with the `forge` host action, or the one S-1030 decides, and refused while it is off or the project does not use pull-request acceptance.
- [ ] The forge threads (`flai/internal/serve/forge.go`, about lines 223 and 286) carry **Push to the forge** for their story. The operator's words name no command.
- [ ] The review page's forge status (`ForgeStatus.svelte`) draws **Push to the forge** with S-1032's `Actions.svelte` where a push is due, and follows the pull request's status after it.
- [ ] Tests cover the method, refused and run; the thread's action; and the button.
- [ ] `docs/users/flai-reference.md` lists the method, and `docs/users/flaiover.md` the button.

## Tasks
- T-4435 A host API method pushes a story's branch to the forge, behind the forge host action
- T-4436 The forge threads carry Push to the forge in place of flai forge push
- T-4437 The review page's forge status draws Push to the forge and follows the pull request after it
- T-4438 The flai reference lists the forge push method and the dashboard guide its button

## Notes

One of the epic's proposed story 5. S-1034 gives the same threads their **Turn on forge** and **Accept** actions; this story adds the push.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/forge_push.go`, `forge_push_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: a write spec's `build` runs `flai forge push`, and `forgeAcceptance` already judges pull-request acceptance for `accept.run`. |
| `flai/internal/serve/forge.go` and its test | Criterion 2. S-1034 changes the same texts; a trial merge judges it. |
| `flaiover/src/lib/components/ForgeStatus.svelte` and its test | Criterion 3. Layout: the review page's forge status. |
| `docs/users/flai-reference.md`, `docs/users/flaiover.md` | Criterion 5. |

Not taken: `docs/users/flai.md` (38%), `design/system/flaiover-dashboard.md` (36%), and `design/system/flai-cli.md` (34%). Their co-change comes through `writes_methods.go`, which every host method changes, not through the forge. No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the review page's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 30m. The method's refusal under local acceptance and the button's follow-up on the pull request add to what the size counts.
- Cost of delay: waiting for the epic's input on TH-1580.
