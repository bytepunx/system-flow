---
id: T-4983
type: task
nature: remediation
title: storygit answers the project's main branch whatever the main checkout has checked out, so a sync and a new story branch never take another
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:12Z
updated: 2027-01-02T10:51:47Z
transitions: []
stream: S-1150
tags: [cli, go]
touches: [flai/internal/storygit/storygit.go, flai/internal/storygit/projectmain.go, flai/internal/storygit/trial.go, flai/internal/storygit/storygit_test.go, flai/internal/storygit/projectmain_test.go, flai/internal/storygit/refs_test.go, flai/internal/storygit/trial_test.go, flai/internal/storygit/sync_test.go, flai/internal/storygit/open_test.go, flai/internal/storygit/folder_test.go, flai/internal/storygit/committed_test.go, flai/internal/storygit/delegate_settings_test.go, flai/internal/designsystem/proposals_test.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/state_test.go, flai/internal/mergequeue/preflight_test.go, flai/internal/preview/accept_test.go, flai/internal/verify/story_test.go, flai/internal/serve/forge_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/verifyjob_test.go, flai/cmd/check_test.go, flai/cmd/verify_test.go, flai/cmd/kluster_test.go, flai/cmd/accept_test.go, flai/cmd/stream.go, docs/users/flai-reference.md]
after: [T-4982]
---
# T-4983 storygit answers the project's main branch whatever the main checkout has checked out, so a sync and a new story branch never take another

## Work

Write the reproducing test first, with real git, in `flai/internal/storygit/sync_test.go`: a main checkout with `template-upgrade`, one commit ahead of main, checked out, and a story branch cut from main. `Sync` rebases the story onto `template-upgrade` today. It must rebase it onto main, and the story's branch must not hold the other branch's commit.

Then change what every caller reads:

- `MainBranch` in `storygit.go` answers `ReadProjectMain`'s `Main`. It fails only when nothing names a main branch or git cannot read the refs. Its callers stay as they are.
- `readRefs` in `trial.go` also reads `refs/remotes/origin/HEAD`, in its one `git for-each-ref`, so that `Heads.Main` and the trial merge's base follow the same rule with no second git call (S-0698). Keep the choice of main in one function that `ReadProjectMain` and `readRefs` share.
- `OffMainError` in `projectmain.go` says what to do when flai guessed main wrongly. Today it does so only when origin's default named main. When a local `main` or `master` did, it says: with a remote, set origin's default with `git remote set-head origin <branch>`; with none, rename the branch that is not main, as in `git branch -m main <new name>`. T-4985 and T-4986 show these words.
- The comments of `MainBranch`, `Heads`, `ReadProjectMain`, and `refs` say what they answer now.
- The help of `flai stream sync` in `flai/cmd/stream.go`, which says "the branch checked out in the main checkout", names the project's main branch. Write `docs/users/flai-reference.md` again with `make flai-reference`.

The other test files in this task's touches script git for the code under test and answer `rev-parse --abbrev-ref HEAD`. Make each answer the `for-each-ref` that `MainBranch` runs now. `grep -rn "abbrev-ref" flai --include='*_test.go'` lists them. Some of its hits read a worktree's own branch and stay as they are. `flai task done` takes off the files that turn out not to change.

What refuses a landing is T-4985's and T-4986's, and stays as it is here.

It waits for T-4982, whose ADR says which steps go on from main.

## Done when

- The reproducing test passes, and fails on the code before this task.
- Tests with real git cover, with another branch checked out: a story branch opened from main's head, a sync, `Heads.Main`, and a trial merge's base. They cover the same with a detached HEAD, with origin's default naming `develop`, with a lone `master`, and with one branch of another name, which is then main.
- Tests cover `OffMainError`'s words for each way main was named, with a remote and with none. In a project on `develop` with an unused `main` and no remote, the rename it names makes `develop` main.
- Failure paths are covered: git that cannot read the refs, a repository with no commit, and a main branch that `origin/HEAD` names and the clone lacks. Each error names the main checkout and what git said.
- `ReadHeads` and the trial merge still run one `for-each-ref` each.
- `flai test` passes on the changed paths, and so does `flai test --suite integration-changed` on `flai/internal/storygit`, since the close-out runs neither the real-git tests nor the importers'.

## Notes
