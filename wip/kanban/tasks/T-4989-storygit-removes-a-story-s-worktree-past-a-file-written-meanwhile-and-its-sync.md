---
id: T-4989
type: task
nature: remediation
title: storygit removes a story's worktree past a file written meanwhile, and its sync and open know a folder that is no worktree
status: backlog
parent: S-1151
owner: alex
created: 2027-01-02T10:48:29Z
updated: 2027-01-02T10:59:12Z
transitions: []
stream: S-1151
tags: [cli, go, git, tests]
touches: [flai/internal/storygit/remove.go, flai/internal/storygit/remove_test.go, flai/internal/storygit/open.go, flai/internal/storygit/open_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go]
---
# T-4989 storygit removes a story's worktree past a file written meanwhile, and its sync and open know a folder that is no worktree

## Work

- Add two functions in a new file, `flai/internal/storygit/remove.go`.
- The first says whether git lists a folder as a worktree. It reads `git worktree list --porcelain` in the main checkout, and compares paths with symlinks resolved, as `IsWorktree` does. It has three answers: listed, not listed, and an error when git cannot answer. `IsWorktree` cannot decide a deletion, since it answers no for a git that failed too.
- The second removes a story's worktree after its branch has landed. It asks the first before it changes anything:
  - Git cannot answer: keep the folder and return the error.
  - Git lists the folder: run `git worktree remove` without `--force`, so that git still refuses a worktree with uncommitted changes.
  - Git does not list it: an earlier run left it, and nothing shows that it was clean. Remove it only when it holds nothing but files under `.flai-cache`, since caches are no work. Otherwise keep it, and answer that it stays because it may hold work.
- When git's removal fails, ask again whether git lists the folder:
  - Git cannot answer: keep the folder and return the error.
  - Git still lists it: git refused before it deleted anything, as for uncommitted changes or a lock. Return git's error and delete nothing.
  - Git no longer lists it: git's own clean check had passed in this same run, and the deletion stopped partway on a file written meanwhile. Remove what is left, trying again for a short, bounded time while a writer adds files, then run `git worktree prune`.
- A folder that stays, because it may hold work or because it cannot be deleted, is an outcome with its reason that the caller can warn of, not an error.
- The test for a folder with nothing but caches is one function, which the open step below uses too. A symlink outside `.flai-cache` counts as another file, and so does a folder that cannot be read through.
- `Rebase` in `flai/internal/storygit/sync.go` refuses a folder that `IsWorktree` says is none, before it runs any other git command there. The words name the folder, say that git does not know it as a worktree, and name `flai stream open S-nnnn`. `flai stream sync` and the acceptance both call it.
- `flai task done` takes the story's folder with `os.Stat` alone in `flai/internal/taskdone/taskdone.go`. Refuse a folder that is no worktree there too, before its commit step.
- `removeCrashedWorktree` in `flai/internal/storygit/open.go` also clears a folder git does not know whose only files are under `.flai-cache`. The dashboard's **Open the narrative** then brings back the worktree of a story left that way. Any other such folder is still refused.

The sync and `flai task done` delete nothing, so they may take a git that cannot answer as no worktree.

It waits for no task.

## Done when

- A test with real git leaves the state I-0540 describes: its runner lets git's removal run, then writes a file under the folder's `.flai-cache/component-props` and returns git's `Directory not empty` failure. The function ends with no folder left, and `git worktree list` does not name it. A file written before git's removal starts shows nothing, since git deletes ignored files.
- Tests show that the folder and an uncommitted change in it are kept whole, with the error returned, when git cannot answer: once when the first `git worktree list` fails, and once when git's removal and the list after it both fail.
- Tests cover the other failure cases:
  - a worktree with an uncommitted change is kept whole with git's error;
  - a folder git did not list at the start is removed when it holds only `.flai-cache` files, and kept, with the reason that it may hold work, when it holds one other file;
  - a folder that cannot be deleted is reported as left and is no error;
  - a folder that is already gone is no error.
- A test with real git runs the sync in a folder with no `.git` under a main checkout with uncommitted changes. The sync refuses in the new words, and the words name none of main's paths.
- A test shows that `flai task done` refuses in such a folder and commits nothing in the main checkout.
- Tests show that opening a story clears a folder holding only `.flai-cache` files and checks the branch out again, and still refuses one that holds any other file with content.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
