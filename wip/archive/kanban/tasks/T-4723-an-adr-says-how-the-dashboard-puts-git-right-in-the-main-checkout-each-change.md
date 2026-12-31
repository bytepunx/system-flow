---
id: T-4723
type: task
nature: improvement
title: "An ADR says how the dashboard puts git right in the main checkout: each change is tried first, a conflict changes nothing, and no commit, branch, or stash is lost"
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:03:37Z
updated: 2026-12-31T13:38:03Z
transitions:
  - to: ready
    at: 2026-12-31T13:36:15Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T13:36:15Z
    by: system-flow
  - to: done
    at: 2026-12-31T13:38:02Z
    by: agent-S-1096
stream: S-1096
tags: [cli, dashboard]
touches: [design/adrs/README.md, design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md]
usage:
  source: log
  seconds: 107
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 971
      output: 9168
      cache_read: 1006412
      cache_write: 51591
      cost: 0.8013
    - model: claude-sonnet-5-6
      input: 62
      output: 47833
      cache_read: 2625141
      cache_write: 424087
      cost: 1.8012
---
# T-4723 An ADR says how the dashboard puts git right in the main checkout: each change is tried first, a conflict changes nothing, and no commit, branch, or stash is lost

## Work

First, since every later task builds what this decides. Read the answer on the plan's thread before writing: it stands over the points below. Write the ADR with `flai adr new`, refining ADR-0385 and ADR-0402. It decides:

1. **The methods.** One read and five writes of the host API: the read `main.status`, and the writes `main.update`, `main.restore`, `main.switch`, `main.remote`, and `forge.branch_delete`.
2. **Tried first.** A write that can conflict is tried in a scratch worktree. On a conflict it refuses, names the paths, and leaves the main checkout, its branches, and its stashes as they were.
3. **A merge, not a rebase**, for a remote that has moved. Open story branches are cut from main's commits, and a release tag already pushed must stay in the history.
4. **Nothing lost.** No method forces a push over a branch, resets main, drops a stash, or deletes a local branch. `forge.branch_delete` deletes a story's branch on origin only while it is at the commit the operator was shown.
5. **No way around acceptance.** `main.switch` never takes a story branch's commits to main. It leaves them on the branch.
6. **Host actions.** `main.update` and `main.remote` need `push`, since they serve a publish. `forge.branch_delete` needs `forge`. `main.restore` and `main.switch` need none, as `main.stash` needs none.
7. **Off main warns.** The dashboard says when the main checkout is on another branch and offers to put it back. It holds no landing.
8. **What stays in a shell.** Settling a merge that conflicts, pushing main outside a publish, and the clean-up steps the plan leaves out, with the reason or the issue for each.

Give the alternatives the plan's thread lists.

## Done when

- The ADR is accepted, has topics, and is in the index.
- It states each point above as the operator confirmed it.
- `flai check --strict` and the markdown lint pass.

## Notes
