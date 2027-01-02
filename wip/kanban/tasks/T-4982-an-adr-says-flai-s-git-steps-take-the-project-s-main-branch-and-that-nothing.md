---
id: T-4982
type: task
nature: remediation
title: An ADR says flai's git steps take the project's main branch, and that nothing lands while the main checkout is off it
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:46:57Z
updated: 2027-01-02T10:51:39Z
transitions: []
stream: S-1150
tags: [cli, adr]
touches: [design/adrs/README.md, design/system/flai-cli.md, design/system/workflow.md]
---
# T-4982 An ADR says flai's git steps take the project's main branch, and that nothing lands while the main checkout is off it

## Work

Read the answer on the plan's thread, TH-1878, first: it confirms or changes the decisions below.

Write the ADR with `flai adr new` and accept it. It refines ADR-0418, whose §3 leaves `storygit.MainBranch` and its callers on the branch checked out, and ADR-0429, whose §7 holds no landing while the main checkout is off main. Say in the Context that it replaces those two points and nothing else of either ADR. The operator confirmed §7 on the plan for S-1096 (D-0850), so say what changed since. I-0606 is the case: a story was rebased onto `template-upgrade`, the branch left checked out in the main checkout, and sent back on the conflicts.

The plan proposes these decisions. Change one with a reason if the code speaks against it.

1. **One rule for main.** `storygit.MainBranch` and `storygit.Heads.Main` answer the project's main branch by ADR-0418 §1, whatever is checked out. No manifest setting names it.
2. **What only reads main goes on from main.** While the main checkout is on another branch or none, a story's branch is still cut from main, rebased onto main, and compared with main: `flai stream sync`, the rebase and resolve job, the lane's state job, `flai verify`, `flai stream diff`, and the trial merges. Agents keep working, and no story takes up the other branch.
3. **What lands waits.** An acceptance, by hand, by the lane, or by the merge queue, merges and commits in the main checkout, so it changes nothing while the checkout is off main. A hand acceptance is refused. The lane and the queue hold, with the preflight's one thread to the operator, and go on by themselves once the checkout is back on main. No story is sent back and no approval is lost for it.
4. **flai's own small commits wait too.** A send-back's commit (ADR-0360) and the commit of the issues a story remediates (ADR-0352) are left uncommitted off main, with a warning. Going back on main keeps uncommitted files, and the next acceptance commits them.
5. **The way back is a button.** Each refusal and the hold name the branch checked out, main, and the page Ops › Main checkout, which puts the checkout back (`main.switch`).
6. **A wrong guess has a way out, with or without a remote.** A project that works on `develop` and also has a `main` sets origin's default with `git remote set-head origin develop`. With no remote there is no default to set, so it renames or deletes the `main` it does not use, and flai then takes the branch checked out. The same holds for an unused `master`. Each refusal and the hold name the way that fits.

Give the reasons against the alternatives:

- a landing that goes on off main, as ADR-0429 §7 has it: a story rebased onto main cannot be fast-forwarded into a branch that left main, and where it can, it lands on the wrong branch;
- a refusal of the sync and of a story's start too, as I-0606 proposes: it would stop every agent for a state one button clears;
- a manifest setting for main: ADR-0418 rejected it, and decision 6 corrects a wrong guess;
- a warning of `flai check`: CI and a clone on a feature branch would meet it, and the board says it already.

Name the cost: until its guess is corrected, a project on `develop` with a `main` lands nothing, and its new stories are cut from `main`. ADR-0429 feared such a hold, so say why it is now accepted: the refusal names both branches and the way out, and the hold clears on the next look.

Bring these in line:

- `design/system/flai-cli.md`: the rows of `flai stream open`, `flai stream sync`, `flai accept`, and `flai queue`, and what the entries of `main.status` and `main.switch` say of a story synced while the checkout is off main.
- `design/system/workflow.md`: the lane's preflight and its failure table, the merge queue's hold, and the send-back's commit.

It waits for nothing. Every other task builds on its decisions.

## Done when

- The ADR is accepted, links ADR-0418, ADR-0429, ADR-0234, ADR-0352, and ADR-0360, and states each decision above or why it differs.
- The two design documents say which steps go on and which wait while the main checkout is off main.
- `flai check --strict` and the markdown lint pass.

## Notes
