---
id: T-5055
type: task
nature: improvement
title: main.init makes the project's folder a git repository, or writes a missing .git/config again, and an action carries it
status: backlog
parent: S-1170
owner: alex
created: 2027-01-02T12:12:53Z
updated: 2027-01-02T12:13:39Z
transitions: []
stream: S-1170
tags: [cli, dashboard]
touches: [flai/internal/storygit/gitstate.go, flai/internal/storygit/gitstate_test.go, flai/internal/hostapi/main_init.go, flai/internal/hostapi/main_init_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
---
# T-5055 main.init makes the project's folder a git repository, or writes a missing .git/config again, and an action carries it

## Work

It waits for no task.

**How git stands in the folder.** In a new file, `flai/internal/storygit/gitstate.go`, tell from the files alone, asking git nothing, which of these a project's root is in:

- a repository with its `.git/config`;
- a repository whose `.git/config` is missing;
- a repository whose `.git/config` is a folder, which docker makes, as the root user, of a missing bind mount;
- no `.git` at all, or an empty `.git` folder, in no other repository;
- no `.git` of its own, inside another repository's folder;
- a `.git` that is a file, as in a linked worktree or a submodule;
- a `.git` folder with files in it that is no repository, such as one with no `HEAD`.

Git is not asked: what it answers for a checkout with a broken config may be no more than an error. The plan could not run git, so check with real git what `git init` does in each state before relying on the steps below.

**The method.** Add the host API write `main.init`, in `flai/internal/hostapi/main_init.go`, which takes nothing and runs in flai serve's own process, as `main.switch` does. It needs no host action, by ADR-0429's rule for a method that changes only the main checkout.

- With no `.git`, it runs `git init --quiet --initial-branch=main`, as `flai new` does, and commits nothing.
- With the config missing, it runs `git init --quiet`, which writes the config again and leaves the commits, branches, and stashes. When the config is a folder and empty, it removes that folder first.
- With nothing to put right, it changes nothing and answers so, so that a second press does no harm.

It answers what it did, the branch, whether the repository has a commit, and whether it has a remote. Its words for the journal and the button say what is still to do: a repaired config has lost its remote, which is added on the same page, and a new repository has no commit.

It refuses, changing nothing, with a reason and words for the operator: a folder inside another repository, naming it, since a repository inside another drops out of it; a `.git` that is a file; a `.git` folder that is no repository; a config folder that holds files; and git not on `PATH`. When git cannot read after the repair the commit `HEAD` was at before it, the new config is taken away again and the method says so.

**The actions.** Add a constructor to `flai/internal/actions/action.go`, with its `example` and its labels as constants. The labels are **Make it a git repository** and **Write .git/config again**. Both are followed through `run.status`, and both ask first. The first question says that nothing is committed. The second says that the settings and the remote the old file held are gone, and that the commits are kept.

List the method in the tests and tables that `code-quality.md` names under its project additions, in `METHODS` in `flaiover/src/lib/server/agent.ts`, and as an item of its own in the host API's list in `design/system/flai-cli.md`.

## Done when

- [ ] Tests with real git run the method on a folder with no `.git`, on a repository whose config is missing, and on one whose config is an empty folder. Each is a repository with a config after it, and the commits, the branches, a stash, and uncommitted files of the last two are as they were.
- [ ] A second call changes nothing and says so.
- [ ] Tests cover each refusal, and that it changed nothing: inside another repository, `.git` a file, `.git` no repository, a config folder with a file in it, git not on `PATH`, and `git init` failing.
- [ ] A test covers the repair that is taken back because git cannot read the commit afterwards.
- [ ] Each state of the folder has a test in `gitstate_test.go`.
- [ ] Both actions decode as the method takes them, and the same `request_id` sent twice runs once.
- [ ] `flai-cli.md` describes the method, and `flai test` on the changed paths passes.

## Notes
