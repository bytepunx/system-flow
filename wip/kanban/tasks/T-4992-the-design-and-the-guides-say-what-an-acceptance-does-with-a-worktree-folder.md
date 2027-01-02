---
id: T-4992
type: task
nature: remediation
title: The design and the guides say what an acceptance does with a worktree folder that stays and how a story gets its worktree back, and I-0540 is closed
status: backlog
parent: S-1151
owner: alex
created: 2027-01-02T10:49:05Z
updated: 2027-01-02T10:59:26Z
transitions: []
stream: S-1151
tags: [docs, cli]
touches: [design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0540-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md, design/issues/summary.md]
after: [T-4990, T-4991]
---
# T-4992 The design and the guides say what an acceptance does with a worktree folder that stays and how a story gets its worktree back, and I-0540 is closed

## Work

- `design/system/flai-cli.md`: in the rows for `flai accept`, `flai stream sync`, and `flai stream open`, and in the passage on rebase and resolve, say how flai tells a story's worktree from a folder git does not know, what the acceptance does when the removal fails, when it deletes such a folder and when it keeps it, and which steps refuse one.
- `docs/users/flai.md`: under **Story branches**, say that an acceptance goes on when the worktree's folder stays, and names the folder and the reason in a warning. Say what to do with a folder that may hold work: look through it, then delete it. Say that the acceptance stops and keeps a worktree changed meanwhile, or one git cannot answer for. Say that `flai stream open` makes the worktree again over a folder that holds only flai's caches.
- `docs/operators/index.md`: the row of the step table for a story in progress or in review that has no worktree covers a folder git does not know too, with **Open the narrative** as its step.
- No flag, setting, or host method changes, so `docs/users/flai-reference.md` and `docs/operators/settings.md` stay as they are. If a command's help changed in an earlier task, write the reference again with `make flai-reference`.
- Close the issue with `flai issue close I-0540 --reason`, naming what fixed each of its three causes, and that the props cache stays in the worktree, as the story's Planning note says.

It waits for T-4990 and T-4991, whose behavior it describes and whose fixes the closing reason names.

## Done when

- The three documents describe the behavior the code now has, each step in a sentence or list item of its own.
- I-0540 is closed with its reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
