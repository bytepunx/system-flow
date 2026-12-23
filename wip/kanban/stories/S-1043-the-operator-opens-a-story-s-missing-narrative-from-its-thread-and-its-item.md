---
id: S-1043
type: story
nature: improvement
title: The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:00:55Z
updated: 2026-12-23T04:25:36Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, workflow]
touches: [flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_streams_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", docs/operators/index.md, docs/users/flai-reference.md, docs/users/flai.md, design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md]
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
  delivery: 2026-12-25T20:33:00Z
  basis: "Raised from flai forecast's 34m: a host method, actions in two flai serve answers, an item page button, docs, and an issue updated, as S-1020's page with its route took about 1h."
  by: system-flow
  at: 2026-12-23T04:12:33Z
finalized:
  by: alex
  at: 2026-12-23T04:25:36Z
---
# S-1043 The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open

## Goal

A story whose start a crash cut short, or whose narrative is missing, cannot be closed out or rebased: flai serve's close-out and rebase-and-resolve answers tell the operator to run `flai stream open` on the host. That is part of [I-0491](../../../design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md). A host API method opens the narrative (`flai stream open`), and those answers, and the item page of a story in progress with no narrative, draw **Open the narrative**, followed to its outcome.

## Acceptance criteria

- [ ] A host API write method, such as `stream.open`, opens or reopens a story's narrative as `flai stream open` does (`flai/cmd/stream.go`, `openStream`). It is registered beside the other stream writes (`streamSpecs` in `flai/internal/hostapi/writes_streams.go`), with the host action S-1030 decides, and refused for a story that is not in progress or in review.
- [ ] The close-out's answers (`verifyPass.answer` in `flai/internal/serve/verifyjob.go`) and the rebase-and-resolve refusals (`resolveRefusal` and `rebase` in `flai/internal/serve/resolvejob.go`) that name `flai stream open` carry **Open the narrative**. The words a story's agent reads keep the command.
- [ ] The item page (`routes/items/[id]`) of a story in progress or in review with no narrative draws **Open the narrative** with S-1032's `Actions.svelte`, and shows the narrative once it is open.
- [ ] Tests cover the method, refused and run; the answers' action; and the item page's button.
- [ ] The operators guide's I-0491 row no longer names finishing a story's start. `docs/users/flai-reference.md` lists the method. I-0491 records that this step is done and stays open for its other steps.

## Tasks
- T-4439 A host API method opens or reopens a story's narrative, beside the other stream writes
- T-4440 The close-out's answers and the rebase-and-resolve refusals carry Open the narrative where they name flai stream open
- T-4441 The item page of a story with no narrative draws Open the narrative and shows it once open
- T-4442 The operators guide's I-0491 row drops finishing a story's start, the flai reference lists the method, and I-0491 records it

## Notes

One of the epic's proposed story 5.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/writes_streams.go`, `writes_streams_test.go` (new), `contract_test.go` | Criterion 1. Layout: `streamSpecs` holds the stream writes. D-0612 for `contract_test.go`. |
| `flai/internal/serve/verifyjob.go`, `resolvejob.go`, and their tests | Criterion 2. Layout: `verifyPass.answer`, `resolveRefusal`, and `rebase`. S-1029, S-1031, and S-1034 change these files too; a trial merge judges it. |
| `flaiover/src/routes/items/[id]/+page.svelte`, `item.svelte.test.ts` | Criterion 3. Layout: the item page shows a story's narrative. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0491 file | Criterion 5. |
| `docs/users/flai.md` | Co-change, 45%: it describes `flai stream open` and a story's start. |

Not taken: `design/system/flai-cli.md` (41%), whose co-change comes through the host API files every method changes, and `docs/operators/settings.md` (30%), since no setting changes. No folder touch.

`after`:

- S-1031: this story reads its action type, for the answers' action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the item page's button.

Figures:

- Forecast 1h, raised from `flai forecast`'s 34m. The work is a host method, actions in two flai serve answers, an item page button, docs, and an issue updated. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
