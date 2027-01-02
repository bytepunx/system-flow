---
id: T-4988
type: task
nature: remediation
title: The guides say what waits and what goes on while the main checkout is off main, and I-0606 is closed
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:57Z
updated: 2027-01-02T10:52:02Z
transitions: []
stream: S-1150
tags: [docs]
touches: [docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, design/issues/I-0606-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md, design/issues/summary.md]
after: [T-4984, T-4985, T-4986, T-4987]
---
# T-4988 The guides say what waits and what goes on while the main checkout is off main, and I-0606 is closed

## Work

- `docs/users/flai.md`: the sync goes onto the project's main branch whatever is checked out; `flai accept` refuses off main; § When the main checkout holds the queue gains the branch as a cause, for the queue and the lane, with the way back. Say how flai tells which branch is main, by a link to the section on template upgrades that says it already.
- `docs/operators/index.md`: the row on `git remote set-head` in § What you still do in a shell names template upgrades alone. A landing needs the same correction now. Say what a project that works on `develop` and also has a `main` does: with a remote, `git remote set-head origin develop`; with none, it renames or deletes the `main` it does not use.
- `docs/operators/runbooks/migrate.md`: "A sync rebases a story onto the branch checked out in the main checkout" is no longer so. Keep the check with `git log main..story/S-nnnn`, for a story synced by an older flai.

Then see what `flai release --pending` does while the main checkout is on another branch. The story does not change publishing. If it tags or pushes the other branch's head, file that with `flai issue new`, and link ADR-0429 §7.

Close the issue last: `flai issue close I-0606 --reason` says what fixed it, names the ADR, and names the issue on publishing if there is one. Commit it with `--commit` in the story's worktree.

It waits for the four tasks before it, whose behavior and words it describes.

## Done when

- The three guides match what the code does off main, and no guide says that flai takes the branch checked out as main.
- The operators guide gives the way out of a wrong guess with a remote and with none.
- I-0606 is closed with a reason that says what fixed it, and `design/issues/summary.md` is current.
- `flai check --strict` and the markdown lint pass.

## Notes
