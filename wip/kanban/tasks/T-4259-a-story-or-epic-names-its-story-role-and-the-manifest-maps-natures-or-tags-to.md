---
id: T-4259
type: task
nature: feature
title: A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:03Z
updated: 2026-12-17T23:32:58Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/item.go, flai/internal/workitem/create.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/itemedit.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go]
---
# T-4259 A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides

## Work

Add what the ADR decides for choosing a story role: on the recommended answer, a `role` field on a story and an epic, set with `flai edit` and `item_edit`, and a manifest mapping from a nature or a tag to a role. Parse and write both. Waits for no task.

## Done when

- `manifest_test.go` and the item tests read and write the field and the mapping, and `flai edit` and `item_edit` set and clear the field.

## Notes

- Re-plan by planner-S-1005: four touches added.
  - `flai/internal/workitem/front-matter-fields.txt`: flai refuses an item whose front matter has a field this list lacks. The new field needs an entry in `item:` and in `item.types:` (`role=epic,story`).
  - `flai/internal/itemedit/itemedit.go`: both `flai edit` and `item_edit` apply their changes here.
  - `flai/cmd/edit_test.go` and `flai/internal/mcpserver/items_write_test.go`: they cover setting the field and clearing it.
