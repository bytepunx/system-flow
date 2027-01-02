---
id: I-0540
title: flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back
class: defect
status: open
count: 1
cost: 13m
first_reported: 2026-12-24T22:16:38Z
last_reported: 2026-12-24T22:16:38Z
updated: 2027-01-02T08:59:09Z
---

# I-0540 flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back

## Description
flai accept fails its git worktree remove when a check writes node's component-props cache into the worktree meanwhile, stops after the fast-forward, and the rebase and resolve job then syncs the dead folder against the main checkout and sends the story back

## Instances

### 2026-12-24T22:16:38Z
Project: authstar.
Met in authstar as its I-0109 (S-0108, S-0131, S-0141 twice), transferred here by authstar's S-0129 with the operator's leave (authstar TH-0306). Each time flai accept fast-forwarded main to story/S-nnnn, then git worktree remove .flai-cache/worktrees/S-nnnn failed with 'Directory not empty' (serve.log, accept.run). The folder left behind held only .flai-cache/component-props/<project> and component-props-kept, with no .git file, and git's admin folder .git/worktrees/S-nnnn was gone. The acceptance wrote no move to done and no accept and archive commit. flai serve's rebase and resolve job then ran flai stream sync in the dead folder; git walked up to the main checkout, the sync refused on main's uncommitted wip/ and design/digest/ paths, and flai sent the story back (authstar TH-0252, TH-0274, TH-0280, TH-0281). Cause, traced at system-flow 51553f544: (1) mergeStoryBranch in flai/cmd/branch.go runs git worktree remove without --force after the fast-forward, while a flai check of the worktree runs: the components.examples rule (exampleProps in flai/internal/check/check_records.go) calls components.ReadProps with the worktree as root, whose node writes PropsCacheDir(root, project) and KeptPropsPath into the worktree, so git's delete fails; git still deletes the .git file and the admin folder. It happens only where the sub-project's node_modules is installed in the worktree. (2) mergeStoryBranch returns that error as it is, and sendBackUnsettled in flai/cmd/accept.go passes it through, so the acceptance stops with main already holding the branch. (3) lookBehind in flai/internal/serve/autoresolve.go asks for a rebase and resolve once the branch lacks main's newer commits; answer in flai/internal/serve/verifyjob.go checks the worktree only with os.Stat(...).IsDir(), and resolveJob.rebase runs flai stream sync in a folder with no .git, which git resolves to the main checkout; mergeStoryBranch opens with the same os.Stat test. Proposed fix: (a) once the fast-forward is made, a failed removal does not stop the acceptance: remove with --force, remove what is left and git worktree prune, else warn naming the folder and go on to done and the commit; (b) test a story's worktree with git, <path>/.git present and git -C <path> rev-parse --show-toplevel equal to <path>, in mergeStoryBranch, the verify pass's request check and lookBehind, and flai stream sync, refusing a folder that fails it with what to do; (c) keep ReadProps' cache out of a story's worktree, under the main checkout's .flai-cache keyed by story, or have the acceptance wait for a running check of the story. Tests: an acceptance whose runner writes a file into the worktree between the fast-forward and the removal still ends done with its commit and no folder left; a resolve request on a worktree folder with no .git is refused without reading the main checkout's status. Workaround until it ships: move the folder to .flai-cache/worktrees-broken/, git worktree prune, flai stream open S-nnnn, flai stream sync S-nnnn.

## Remediation

Story S-1151 remediates this issue, created from it at 2027-01-02T08:59:09Z.
