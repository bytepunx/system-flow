---
id: T-4438
type: task
nature: improvement
title: The flai reference lists the forge push method and the dashboard guide its button
status: done
parent: S-1042
owner: alex
created: 2026-12-23T04:00:42Z
updated: 2026-12-25T00:38:08Z
transitions:
  - to: ready
    at: 2026-12-25T00:28:21Z
    by: agent-S-1042
  - to: in-progress
    at: 2026-12-25T00:28:21Z
    by: agent-S-1042
  - to: done
    at: 2026-12-25T00:38:08Z
    by: agent-S-1042
stream: S-1042
tags: [docs]
touches: [docs/users/flai-reference.md, docs/users/flaiover.md, flai/cmd/forge.go, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md]
after: [T-4436, T-4437]
usage:
  source: log
  seconds: 587
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 774
      output: 14095
      cache_read: 3476441
      cache_write: 135020
      cost: 1.828
---
# T-4438 The flai reference lists the forge push method and the dashboard guide its button

## Work

Criterion 5, and the design and guides. It waits for T-4436 and T-4437, whose behaviour it describes.

- `flai/cmd/forge.go`: `flai forge push`'s help names the host API method `forge.push`, the `forge` host action it needs, and **Push to the forge** on the review page and the failure thread. Then regenerate `docs/users/flai-reference.md` (and, if it changes, the flag index) with `make flai-reference` (D-0711).
- `docs/users/flaiover.md`: **Push to the forge** on the review page's forge status and on the failure thread.
- `design/system/flaiover-dashboard.md`: the `GET /api/items/:id/forge` row gives `forge.status`'s `push`, `push_due`, and `actions`; the review page's forge status draws the button; inventory row A21's place says the push is `forge.push`.
- `design/system/flai-cli.md`: the `flai forge push` row and § The forge pass's failures bullet name `forge.push` and **Push to the forge**.
- `docs/operators/index.md`: drop the shell-list row for `flai forge push` (the gap is closed), and say the button where the guide tells the operator to push one story.

## Done when

- Each says what the code does, and `docs/users/flai-reference.md` matches `make flai-reference`.
- `flai test` on the changed paths passes, the markdown lint included.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1042 as TH-1588 agreed, and by agent-S-1042 for the design and operators guide.
