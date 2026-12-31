---
id: ADR-0429
title: "The dashboard puts git right in the main checkout through host API methods that try each change first, change nothing on a conflict, and lose no commit, branch, or stash"
status: proposed
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0385, ADR-0402]
topics: [dashboard, cli, git, release]
---

# ADR-0429 The dashboard puts git right in the main checkout through host API methods that try each change first, change nothing on a conflict, and lose no commit, branch, or stash

## Context

[ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) makes each trip to a shell friction to remove, and [ADR-0402](0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) makes a step the operator is told to take a button. S-1046 gave the main checkout its first such button: `main.stash` sets aside the uncommitted files a hold names. The other git steps in the main checkout stayed in a shell ([I-0490](../issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md)):

- taking a remote's commits before a publish goes through;
- putting back a checkout left on another branch, which on another project went unseen for a day while accepted stories were sent back;
- restoring a stash that `main.stash` made;
- adding the remote;
- deleting a story's branch from the remote when flai could not.

Each of these can lose work when it is done carelessly: a merge that stops halfway leaves the checkout unusable, a reset drops commits, and a forced push drops someone else's. The main checkout is also where flai writes `wip/`, so it is rarely clean.

## Decision

**The dashboard puts git right in the main checkout through host API methods that try each change first, change nothing on a conflict, and lose no commit, branch, or stash.** This refines ADR-0385 with how such a step leaves the shell, and ADR-0402 with the methods its buttons run.

1. **The methods.** One read and five writes:

   | Method | What it does | Host action |
   |--------|--------------|-------------|
   | `main.status` | Reads the branch checked out, the project's main branch, the remote, the stashes `main.stash` made, and the finished stories' branches the clone knows on origin. It asks no remote. | none |
   | `main.update` | Fetches the remote and merges its branch into main. | `push` |
   | `main.restore` | Applies a stash `main.stash` made. | none |
   | `main.switch` | Puts a main checkout left on another branch back on main. | none |
   | `main.remote` | Adds the project's `origin`. | `push` |
   | `forge.branch_delete` | Deletes a story's branch from origin. | `forge` |

2. **Tried first.** `main.update` and `main.restore`, whose changes can conflict, are tried in a scratch worktree under `.flai-cache`. On a conflict the method refuses and names the paths. The main checkout, its branches, and its stashes are then as they were.
3. **A merge, not a rebase, for a remote that has moved.** Open story branches are cut from main's commits, and a release tag that was pushed must stay in the history. A rebase would rewrite both.
4. **Nothing is lost.** No method forces a push over a branch, moves main off a commit that something else put it on, replaces a tag, drops a stash, or deletes a local branch. `forge.branch_delete` deletes `story/S-nnnn` on origin only while it is at the commit the operator was shown.
5. **No way around acceptance.** `main.switch` never takes a story branch's commits to main. It leaves them on the branch, since a story reaches main only when it is accepted.
6. **Host actions.** `main.update` and `main.remote` need `push`, since they serve a publish. `forge.branch_delete` needs `forge`, which already covers what flai does to story branches on origin. `main.restore` and `main.switch` change only the main checkout, and need none, as `main.stash` needs none.
7. **A checkout off main warns and holds nothing.** The board says which branch the main checkout is on, which is main, and that accepted work lands on that branch, and links to the page that puts it back. No landing, acceptance, or publish is held for it. flai tells which branch is main by the rule of [ADR-0418](0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md), and a wrong guess that held landings would stop a project's whole board.
8. **What stays in a shell.** These steps are gaps with no reason to stay, and have an issue of their own, which the [operators guide](../../docs/operators/index.md#what-you-still-do-in-a-shell) names:
   - settling a merge of the remote's commits that conflicts;
   - pushing main outside a publish: the first push to an empty remote, and the push before a project changes to pull-request acceptance;
   - git clean-up after flai could not finish a step of its own.

The page Ops › Main checkout shows what `main.status` reads, with the button for each state. A message that names one of these steps carries its button, or names the page.

## Consequences

- The operator publishes over a moved remote, goes back on main, restores a stash, adds a remote, and deletes a leftover branch from the dashboard.
- A merge commit joins main's history each time main and the remote each gained commits.
- The local branch that `main.switch` leaves is still there, as is the stash that `main.restore` applied. Neither is ever cleaned up by a button.
- Work accepted while the checkout is off main still lands on the wrong branch until someone acts on the notice.
- A scratch worktree is made and removed for each trial, which costs a checkout of the tree.

## Alternatives considered

- **Rebase main onto the remote.** It keeps history linear, but renames the commits open story branches are cut from and drops a pushed tag's commit from the history. Rejected.
- **Try the change in the main checkout and abort on a conflict.** An abort that fails, or a flai that stops between, leaves the checkout mid-merge, which holds every landing. Rejected.
- **Hold every landing and publish while the checkout is off main.** It keeps accepted work off the wrong branch, but a wrong guess at which branch is main stops the board. Rejected.
- **Have the merger settle a conflicting merge of the remote.** It settles a story's rebase in the story's worktree. Settling main's own conflicts needs a session and a review of its own. It is left to the new issue.
- **Do every clean-up step of the dashboard's inventory here.** Neither instance of I-0490 is one of them, and each is a refusal of its own. They are left to the new issue.
- **Move the remote's two methods to a story of their own.** They share their files and their page with the others, so a split saves little. Rejected.
