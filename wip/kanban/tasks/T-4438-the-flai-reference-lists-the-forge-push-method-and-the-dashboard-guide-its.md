---
id: T-4438
type: task
nature: improvement
title: The flai reference lists the forge push method and the dashboard guide its button
status: backlog
parent: S-1042
owner: alex
created: 2026-12-23T04:00:42Z
updated: 2026-12-23T06:44:12Z
transitions: []
stream: S-1042
tags: [docs]
touches: [docs/users/flai-reference.md, docs/users/flaiover.md, flai/cmd/forge.go, design/system/flaiover-dashboard.md]
after: [T-4436, T-4437]
---
# T-4438 The flai reference lists the forge push method and the dashboard guide its button

## Work

Criterion 5. It waits for T-4436 and T-4437, whose behaviour it describes.

- `flai/cmd/forge.go`: `flai forge push`'s help names the host API method `forge.push` and the `forge` host action it needs. Then regenerate `docs/users/flai-reference.md` with `make flai-reference`, since that file is generated from the help.
- `docs/users/flaiover.md`: **Push to the forge** on the review page and on the failure thread.
- `design/system/flaiover-dashboard.md`: the `GET /api/items/:id/forge` row gives `forge.status`'s `push`, and the review page's forge status draws the button.

## Done when

- All three say what the code does, and `docs/users/flai-reference.md` matches `make flai-reference`.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1042 as TH-1588 agreed.
