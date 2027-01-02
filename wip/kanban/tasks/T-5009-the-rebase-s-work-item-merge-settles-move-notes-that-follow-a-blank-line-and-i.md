---
id: T-5009
type: task
nature: remediation
title: The rebase's work item merge settles move notes that follow a blank line, and I-0527 is closed
status: backlog
parent: S-1156
owner: alex
created: 2027-01-02T11:11:02Z
updated: 2027-01-02T11:11:02Z
transitions: []
stream: S-1156
tags: [flai, docs]
touches: [flai/internal/storygit/itemmerge.go, flai/internal/storygit/itemmerge_test.go, design/system/workflow.md, design/issues/I-0527-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md, design/issues/summary.md]
after: [T-5008]
---
# T-5009 The rebase's work item merge settles move notes that follow a blank line, and I-0527 is closed

## Work

`MergeWorkItem` in `flai/internal/storygit/itemmerge.go` settles a rebase that stops on a work item file when one side only appended flai's move notes (ADR-0360 §1). Its `onlyMoveNotes` refuses any appended line that is not a move note, the blank line the task before this one adds included. Left as it is, each send-back would again stop the next rebase of a story whose branch writes to its own file, which S-0922 fixed.

- Let `onlyMoveNotes` take one blank line before the first appended note, and the same under a `## Notes` heading the note adds. Keep taking notes with no blank line, since items and branches written by an older flai hold them.
- Replace the file's own `moveNote` pattern with the matcher `workitem` exports.
- Change the fixtures of `flai/internal/storygit/itemmerge_test.go` to the shape a move now writes, and keep one case in the old shape.
- Look at the merge when both sides' additions start with a blank line, as a note and a branch's new section do. The blank line before each must survive.
- In `design/system/workflow.md`, the paragraph on the work item file's rebase stop (S-0922) says what one side may append. Add the blank line before the first note.
- Close the issue with `flai issue close I-0527 --reason "<what fixed it>"` from the story's worktree, which writes `design/issues/summary.md` again.

ADR-0360 stays as it is: it settles notes "appended at its end" as a move appends them, and this changes only the line between. `flai/internal/metrics/rework.go` and `flai/internal/serve/sendback_record.go` read a note by its own line, so neither changes.

This task waits for the one on the note's writer, since it uses the matcher that task exports and settles the shape that task writes.

## Done when

- A test takes the note from `workitem`'s `Repo.Move` itself, not from a string in the test, and the merge settles it beside a branch's section appended at the same place, with main's side first and with the branch's side first. Each result has a blank line before the note and before the section's heading.
- The merge still settles notes appended with no blank line, and notes that open the `## Notes` section when the other side left the body alone.
- The merge still refuses, with `ErrWorkItemNotSettled`, a side that appends only a blank line, one that appends two before its note, and one that puts another line beside its note, when the other side changes the body too.
- The real-git tests that send a story back and rebase it pass: `flai test --suite integration-changed` on the changed Go files. The close-out does not run them.
- `design/system/workflow.md` says what the merge settles, and its `updated` is today's date.
- I-0527 is closed with a reason naming the fix, and `design/issues/summary.md` no longer lists it as open.

## Notes
