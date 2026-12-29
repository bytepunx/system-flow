---
id: T-4263
type: task
nature: feature
title: The roles README, the design, and the guides describe more than one story role and how a story's is chosen
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:27Z
updated: 2026-12-29T21:34:43Z
transitions: []
stream: S-1005
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/work-hierarchy.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, template/CHANGELOG.md, flai/cmd/guard.go]
after: [T-4261, T-4262]
---
# T-4263 The roles README, the design, and the guides describe more than one story role and how a story's is chosen

## Work

Write `## More than one story role` in the roles README and its template copy. Describe the item's field in `design/system/work-hierarchy.md` § Front matter schema, the manifest's mapping in `design/system/project-manifest.md` and a row for it in `docs/operators/settings.md`, and both in `docs/users/flai.md` and `design/system/flai-cli.md`. Regenerate `docs/users/flai-reference.md` with `make flai-reference` for any flag T-4259 added. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4261 and T-4262, whose behaviour the text describes.

## Done when

- The documents describe what the story built, and the markdown lint, `flai check --strict`, `TestReferenceIsCurrent`, and the settings index test pass.

## Notes

- Planner (planner-S-1005, 2026-12-29): `flai/cmd/guard.go` added for its help alone. Say there that a story's agent is held to its story's resolved role, then run `make flai-reference`. T-4259 has already written the settings row for the mapping's key; review its words here.
