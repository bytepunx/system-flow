---
id: ADR-0418
title: "A template upgrade session starts and finishes only on the project's main branch, the first that exists of origin's default, main, master, and the branch checked out"
status: proposed
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0398]
topics: [template, cli, git]
---

# ADR-0418 A template upgrade session starts and finishes only on the project's main branch, the first that exists of origin's default, main, master, and the branch checked out

## Context

[ADR-0398](0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md) cuts a template upgrade's branch from main's head commit and lands it on main. It does not say how flai tells which branch is main. flai has no record of it: `storygit.MainBranch` answers the branch checked out in the main checkout, whatever it is.

On a checkout left on another branch, `flai upgrade start` therefore cut the upgrade from that branch, and `flai upgrade finish` would have landed on it ([I-0510](../issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md)). On authstar the checkout stood on `template-upgrade`, left by an upgrade made by hand.

TH-1773 asks the operator to confirm the rule.

## Decision

A template upgrade session starts and finishes only while the main checkout is on the project's main branch.

1. **Which branch is main.** The first of these that exists:
   - the branch origin's default names (`refs/remotes/origin/HEAD`), when it is a local branch;
   - the local branch `main`;
   - the local branch `master`;
   - the branch checked out, for a project whose one main branch has another name.
2. **The refusal.** `flai upgrade start` and `flai upgrade finish` refuse a main checkout on another branch, or on none, and change nothing. The refusal names the branch checked out, main, and the way back.
3. **Where it lives.** `storygit.RequireOnMain` holds the rule. `storygit.MainBranch` and its callers, an acceptance and a sync among them, still take the branch checked out.

## Consequences

- An upgrade is never cut from, or landed on, a branch left checked out by mistake.
- A project that works on `develop` and also has a `main` is refused until origin's default is set with `git remote set-head origin develop`. The refusal names that command when origin's default is what named main. With no origin there is no such setting, and only the in-place `flai upgrade` works there.
- A clone with no `origin/HEAD` and neither `main` nor `master` passes on whatever branch it is on, as before.

## Alternatives considered

- **Cut from main's head while the checkout stays on another branch.** The lock and the manifest would still be read from that checkout, and `finish` merges there, so one session would mix two branches.
- **Name the main branch in `system-flow.yaml`.** It is exact, but every project would have to keep one more setting right for a rare case.
- **Take the checked-out branch and warn.** The operator reads the warning, if at all, after the branch is cut.
