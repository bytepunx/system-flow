---
id: T-4991
type: task
nature: remediation
title: flai serve asks for no rebase and resolve, close-out, landing sync, or state job in a story's folder that is no worktree
status: backlog
parent: S-1151
owner: alex
created: 2027-01-02T10:48:57Z
updated: 2027-01-02T10:48:57Z
transitions: []
stream: S-1151
tags: [cli, go, serve, tests]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/resolvejob_test.go]
after: [T-4989]
---
# T-4991 flai serve asks for no rebase and resolve, close-out, landing sync, or state job in a story's folder that is no worktree

## Work

Four places in `flai/internal/serve` take a story's folder for its worktree when `os.Stat` says it is a folder. Each then runs git or `flai stream sync` there, which reads the main checkout when the folder has no `.git`. Judge each with `storygit.IsWorktree`:

- `answer` in `verifyjob.go` refuses a close-out or a rebase and resolve. The refusal names the folder, says that git does not know it as a worktree, and carries **Open the narrative**, as the refusal for a missing worktree does.
- `behindMain` in `autoresolve.go` asks for nothing, as for a story with no worktree.
- The look over the stories in progress in `landsync.go` passes the story over, as it does one with no worktree.
- `runRebase` in `statejob.go` ends as it does with no worktree, `noWorktree` set.

For a story whose agent runs in a container, the host runs git in its worktree only once the git files there are known to name the main checkout (ADR-0274). Ask `IsWorktree` after `gitPointers` or `repairGitPointers` has passed, never before. Both refuse a folder with no `.git` or no registration already: check that, and keep their words.

The labs in these tests use plain folders and git fakes that do not answer `git rev-parse --show-toplevel`: `headGit`, `resolveGit`, and `behindGit`. Have the fakes answer it with the folder they are asked in, rather than change each test.

It waits for T-4989, whose sync refuses such a folder in the words this task's refusals match. It shares no file with T-4990 and can run beside it.

## Done when

- A test asks for a rebase and resolve of a story whose folder holds only `.flai-cache` and no `.git`, under a main checkout with uncommitted changes. The request is refused, no job starts, the story stays in review, and the answer names none of main's paths. It fails on the code before the fix.
- Tests show that the look for stories behind main asks for nothing, the landing's sync passes the story over, and the lane's state job ends with no worktree, each for such a folder.
- Tests cover the failure cases: a story with no folder at all is answered as before; git that cannot answer is taken as no worktree, and nothing runs in the folder; and a container story whose `.git` names another folder is refused before the host's git runs there.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
