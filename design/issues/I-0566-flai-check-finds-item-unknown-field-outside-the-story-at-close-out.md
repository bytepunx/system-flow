---
id: I-0566
title: "flai check finds `item.unknown-field` outside the story at close-out"
class: efficiency
status: closed
count: 6
first_reported: 2026-12-29T01:17:18Z
last_reported: 2026-12-29T03:25:24Z
updated: 2026-12-31T05:23:08Z
---

# I-0566 flai check finds `item.unknown-field` outside the story at close-out

## Description
flai check finds `item.unknown-field` outside the story at close-out

## Instances

### 2026-12-29T01:17:18Z
Story: S-1056.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T01:39:12Z
Story: S-1057.
flai check found outside the story:
`wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T01:47:21Z
Story: S-1056.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T02:28:08Z
Story: S-1065.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T02:31:12Z
Story: S-1076.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T02:49:32Z
Story: S-1076.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

### 2026-12-29T03:25:24Z
Story: S-1077.
flai check found outside the story:
`wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled
`wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md`: field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled

## Remediation
Closed 2026-12-31T05:23:08Z: Fixed by S-1099, with I-0561, whose cause it shares. Its occurrences are the field `evidence`, met by the close-outs of stories whose trees lacked it. By ADR-0424 such a finding is advisory, and a check scoped to another story leaves it out, so no close-out records it. `TestCheckPassesOverAFieldAnotherStorysBranchAdds` shows it. A field that no flai of the project knows is still a note, and still recorded.
