---
id: T-4259
type: task
nature: feature
title: A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:03Z
updated: 2026-12-31T22:46:30Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/item.go, flai/internal/workitem/create.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/itemedit.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/workitem/unknown.go, flai/internal/workitem/fields_test.go, docs/operators/settings.md, docs/users/flai-reference.md]
---
# T-4259 A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides

## Work

Add what the ADR decides for choosing a story role: on the recommended answer, a `role` field on a story and an epic, set with `flai edit` and `item_edit`, and a manifest mapping from a nature or a tag to a role. Parse and write both. Waits for no task.

## Done when

- `manifest_test.go` and the item tests read and write the field and the mapping, and `flai edit` and `item_edit` set and clear the field.
- Tests refuse the field on a task, and a value that is no role's name.

## Notes

- Re-plan by planner-S-1005: four touches added.
  - `flai/internal/workitem/front-matter-fields.txt`: flai refuses an item whose front matter has a field this list lacks. The new field needs an entry in `item:` and in `item.types:` (`role=epic,story`).
  - `flai/internal/itemedit/itemedit.go`: both `flai edit` and `item_edit` apply their changes here.
  - `flai/cmd/edit_test.go` and `flai/internal/mcpserver/items_write_test.go`: they cover setting the field and clearing it.
- Planner (planner-E-0040, 2026-12-29): `fieldTypes` in `flai/internal/workitem/unknown.go` names the item types that carry a field, and `TestFieldsFileIsTheCode` in `fields_test.go` holds `front-matter-fields.txt` equal to it. `fields_test.go` also takes the field's round trip, as `TestFormulaRoundTrips` does.
- Planner (planner-S-1005, 2026-12-29): `docs/operators/settings.md` and `docs/users/flai-reference.md` added. `TestSettingsIndexHasEveryKey` reflects over `manifest.Manifest`, and `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` read the commands' flags. All three run under `-short`, so a new key without its row, or a new flag without `make flai-reference`, fails `flai test` in this task.
- `flai edit` has `--role-model`, `--role-harness`, `--role-config`, and `--unset-role`, which name a story's sub-agent roles. Give the new flag a name that cannot be read as one of them, unless the ADR names it.
- Planner (planner-S-1005, 2026-12-31): `flai/internal/workitem/kept.go` needs no change, so it is no longer among the touches. Since S-1099 a kept items file names a hash of the fields the writing flai reads, so a field added to `Item` makes an older file a miss by itself. D-0807's advice to raise `keptVersion` is from before that.
- Write the field on no item of this repository until a flai that knows it is released (D-0804).
