---
id: I-0490
title: Git state in the main checkout that stops a publish or a landing is put right only in a shell
class: efficiency
status: closed
count: 2
cost: 30m
first_reported: 2026-12-16T16:26:27Z
last_reported: 2026-12-20T22:23:59Z
updated: 2026-12-31T14:50:12Z
---

# I-0490 Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Description
Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Instances

### 2026-12-16T16:26:27Z
Story: S-0977.
When the remote's main moved, a publish is refused until the operator fetches, rebases, and publishes again. When the main checkout holds uncommitted changes, the merge queue holds a story as dirty_main and its panel gives git stash push -- <files> to copy. Changing to pull-request acceptance asks for git push origin main first. The dashboard names the state and the command and can do none of them. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

### 2026-12-20T22:23:59Z
authstar's main checkout had been on a leftover branch, template-upgrade, since 2026-12-19, holding a replace-all upgrade commit, so S-0114 and S-0120 were sent back and the dashboard's template upgrade failed. Putting the checkout back on main takes the operator's shell: committing flai's uncommitted wip, reverting the commit, fast-forwarding main, and deleting the branch. Neither the dashboard nor flai warns that the main checkout is off main, or offers to put it back. The assistant could not do it either: flai guard allows it only git's reads and a few writes, and its rules leave a clone with local changes to the operator.

## Remediation

S-1046 puts right the uncommitted changes that hold a landing, an acceptance, or the preflight. The host API's write `main.stash` sets aside only the files a hold names, in a stash named for the hold, `flai: <hold> hold for <story> at <time>`, and never drops one. The action **Set the changes aside** carries it on the merge queue panel's held-back row, on an acceptance refused as `dirty_main`, on a hand `flai accept --batch` of a story the landing held back, and on the preflight hold's thread for the files a tier's lint fails on.

What stays open here:

- A remote that has moved. A merge over the remote can conflict, and only the merger settles a conflict, so the fetch, the rebase, and the publish again stay a shell step.
- Adding the remote, with `git remote add origin`.
- Deleting a story's branch from the remote, with `git push origin --delete`, when flai could not.
- Restoring a stash **Set the changes aside** made: found by its name with `git stash list`, restored with `git stash apply <stash>`.
- A main checkout left on another branch, as in the instance of 2026-12-20.
- The other rows of the inventory in `design/system/flaiover-dashboard.md` that name this issue as their gap, such as A24, B6, B7, B14, B92, B117, and C43 for a moved remote.

Story S-1096 remediates this issue, created from it at 2026-12-30T12:33:00Z.
Closed 2026-12-31T14:50:12Z: Fixed by S-1096, after S-1046 (ADR-0429). The page Ops › Main checkout and the refusals themselves carry a button for each state recorded here, over six host API methods: `main.status` reads how git stands; `main.update` (**Take the remote's commits**) merges a moved remote and its tags, after which **Publish** comes back; `main.switch` (**Take them to main**, **Leave them on the branch**) puts a main checkout left on another branch back on main; `main.restore` (**Restore the changes**) brings back what **Set the changes aside** kept; `main.remote` (**Add the remote**) and `forge.branch_delete` (**Delete the branch on origin**) do the rest. The instance of 2026-12-16: a publish the moved remote refuses is put right with **Take the remote's commits**, and files that hold a landing with **Set the changes aside**. The instance of 2026-12-20: the board now says when the main checkout is off main and links the page that puts it back. What still takes a shell is I-0621: a merge or a stash that conflicts, a push of main outside a publish (the one before a change to pull-request acceptance among them), and the clean-up after a git step flai could not finish.
