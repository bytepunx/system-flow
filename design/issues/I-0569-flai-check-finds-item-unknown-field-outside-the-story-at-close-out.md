---
id: I-0569
title: "flai check finds `item.unknown-field` outside the story at close-out"
class: efficiency
status: open
count: 2
first_reported: 2026-12-29T02:31:12Z
last_reported: 2026-12-29T02:49:32Z
updated: 2026-12-29T02:49:32Z
---

# I-0569 flai check finds `item.unknown-field` outside the story at close-out

## Description
flai check finds `item.unknown-field` outside the story at close-out

## Instances

### 2026-12-29T02:31:12Z
Story: S-1076.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T02:49:32Z
Story: S-1076.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

## Remediation

The field is valid. S-1064 added `evidence` to work items without raising `keptVersion` in `flai/internal/workitem/kept.go`, the format of flai's cache of parsed items under `.flai-cache/items-*.jsonl`. The installed flai 1.136.1 does not know the field and cached these stories with it marked unknown. A flai that knows it reads the same cache and repeats that finding. Raising `keptVersion` clears it (TH-1690).
