---
id: ADR-0354
title: "flai stream sync and flai task done's sync run a sub-project's install command in the story's worktree when the rebase brings in a path the manifest's projects[].install names, and a failed install warns without failing the sync"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0185]
---

# ADR-0354 flai stream sync and flai task done's sync run a sub-project's install command in the story's worktree when the rebase brings in a path the manifest's projects[].install names, and a failed install warns without failing the sync

## Context

[ADR-0185](0185-flai-accept-runs-a-sub-project-s-install-command-in-the-main-checkout-when-the.md) gave a sub-project an install command in the manifest, `projects[].install`, with the `paths` that call for it. `flai accept` runs it in the main checkout when the accepted change touched one of those paths. A story's worktree gets no such run. When a sync rebases a story's branch onto a main that gained a dependency, the worktree's installed dependencies stay as they were.

[I-0454](../issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md) records the cost. In another project, S-0101 added `pg` ^8.23.1 and `@types/pg` to `keep/package.json` and was accepted while S-0092 waited. S-0092's sync brought the change in, but its worktree's `keep/node_modules` still held `pg` 8.22.0 and no `@types/pg`. Its close-out then stopped at the `keep` tier on type errors in a file S-0092 never touched. Running the project's install script in the worktree by hand fixed it.

Every place a story's branch takes main runs through `storygit.Sync`: `flai stream sync`, `flai task done`'s sync step, and so the close-out and the rebase and resolve job, which run `flai stream sync`. `Sync` knows, after a clean rebase, the commit it rebased onto and the branch's old merge base with it. The paths between the two are what main brought into the worktree.

## Decision

**After a clean rebase, `flai stream sync` and `flai task done`'s sync run, in the story's worktree, the install command of each sub-project whose `install.paths` match a path the rebase brought in from main, and a failed install warns without failing the sync.** This refines ADR-0185, which runs the same command in the main checkout at acceptance.

1. **What is brought in.** The paths that differ between the branch's old merge base with main and the commit the rebase was onto (`git diff --name-only <old base> <onto>`). A rebase that brings in no path, or none an `install.paths` matches, runs nothing. When the old merge base cannot be read, nothing runs and the sync logs why.
2. **Which commands.** Each matching sub-project's command once, in sub-project order, in its folder under the worktree, read from the manifest the rebased worktree holds, with no shell, as ADR-0185 runs it. The command's output goes to standard error.
3. **When.** After the steps that follow a clean rebase, the generated files, the changelogs, the fold, and the lint fix, and before the trial merge and the checks. A sync that continues a rebase the agent resolved (ADR-0294) uses the commit that rebase was onto and the old head its state holds, as its other steps do.
4. **A failure.** A command that fails, or cannot start, is logged at warn with its exit and last lines of output. The text output names the command to run by hand and where. The sync stands: the rebase is done, and the tiers that need the install report it themselves. `--json` lists each run under `installs`, with `project`, `command`, `ok`, and `error`, as `flai accept --json` does.
5. **Where not.** `flai accept`'s own rebase and the merge queue's batch run no install in the story's worktree: the acceptance installs in the main checkout (ADR-0185), and the worktree is removed after.
6. **The code.** The runner moves from `flai/cmd` into `flai/internal/verify`, beside the lint fix it already gives a sync, and `storygit.SyncOptions` takes it as an `Install` function, as it takes `Fix`. A nil `Install` runs nothing.

A project gets this by declaring `install` on each sub-project whose dependencies a worktree holds. Without it, nothing changes.

## Consequences

- A story whose sync brings in another story's dependency change has its worktree's dependencies brought up to date by that sync, so its tiers no longer fail on a dependency it never touched.
- A sync that brings in a lock file takes as long as the install. A sync that brings in none runs nothing.
- A failed install leaves the worktree as it was before this decision, and says so, rather than stopping a rebase that is already done.
- A worktree whose sync brought the change in before this decision is not installed by a later sync that brings in nothing more: install there by hand once.

## Alternatives considered

- **Install at every sync.** It costs an install on every task close and close-out round, for the rare sync that brings in a dependency change.
- **A tier that installs for itself.** This repository's flaiover tiers run `scripts/flaiover-install.sh --if-needed` (S-0482). It fixes one tier of one project at a time, and every project made from the template would have to learn it.
- **Install at `flai story start`.** The worktree is fresh then; the stale install comes from a later sync.
- **Stop the sync on a failed install.** The rebase is done by then, so a stop would only hide a finished sync behind an error, as ADR-0185 found for the acceptance.
