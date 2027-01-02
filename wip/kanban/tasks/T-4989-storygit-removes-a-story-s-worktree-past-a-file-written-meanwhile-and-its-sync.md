---
id: T-4989
type: task
nature: remediation
title: storygit removes a story's worktree past a file written meanwhile, and its sync and open know a folder that is no worktree
status: backlog
parent: S-1151
owner: alex
created: 2027-01-02T10:48:29Z
updated: 2027-01-02T10:48:39Z
transitions: []
stream: S-1151
tags: [cli, go, git, tests]
touches: [flai/internal/storygit/remove.go, flai/internal/storygit/remove_test.go, flai/internal/storygit/open.go, flai/internal/storygit/open_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go]
---
# T-4989 storygit removes a story's worktree past a file written meanwhile, and its sync and open know a folder that is no worktree

## Work

- Add a function in a new file, `flai/internal/storygit/remove.go`, that removes a story's worktree after its branch has landed. It runs `git worktree remove` without `--force` first, so that git still refuses a worktree with uncommitted changes.
- When git's removal fails, ask `storygit.IsWorktree` whether git still knows the folder.
  - Git still knows it: git refused before it deleted anything, as for uncommitted changes or a lock. Return the error and delete nothing.
  - Git no longer knows it: git's own clean check had passed, and the deletion stopped partway on a file written meanwhile. Remove what is left, trying again for a short, bounded time while a writer adds files, then run `git worktree prune`. A folder that stays is an outcome the caller can warn of, not an error.
- `Rebase` in `flai/internal/storygit/sync.go` refuses a folder that `IsWorktree` says is none, before it runs any other git command there. The words name the folder, say that git does not know it as a worktree, and name `flai stream open S-nnnn`. `flai stream sync` and the acceptance both call it.
- `flai task done` takes the story's folder with `os.Stat` alone in `flai/internal/taskdone/taskdone.go`. Refuse a folder that is no worktree there too, before its commit step.
- `removeCrashedWorktree` in `flai/internal/storygit/open.go` also clears a folder git does not know whose only files are under `.flai-cache`, since caches are no work. The dashboard's **Open the narrative** then brings back the worktree of a story left that way. Any other such folder is still refused.

It waits for no task.

## Done when

- A test with real git leaves the state I-0540 describes: its runner lets git's removal run, then writes a file under the folder's `.flai-cache/component-props` and returns git's `Directory not empty` failure. The function ends with no folder left, and `git worktree list` does not name it. A file written before git's removal starts shows nothing, since git deletes ignored files.
- Tests cover the failure cases: a worktree with an uncommitted change is kept whole with git's error; a folder that cannot be removed is reported as left and is no error; a folder that is already gone is no error.
- A test with real git runs the sync in a folder with no `.git` under a main checkout with uncommitted changes. The sync refuses in the new words, and the words name none of main's paths.
- A test shows that `flai task done` refuses in such a folder and commits nothing in the main checkout.
- Tests show that opening a story clears a folder holding only `.flai-cache` files and checks the branch out again, and still refuses one that holds any other file with content.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
