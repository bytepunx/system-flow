---
id: T-4489
type: task
nature: improvement
title: flai serve writes a container story's worktree pointers from the main checkout before its close-out and its record read, and gitPointers names no command
status: done
parent: S-1057
owner: alex
created: 2026-12-23T20:59:55Z
updated: 2026-12-25T23:50:33Z
transitions:
  - to: ready
    at: 2026-12-25T23:28:52Z
    by: agent-S-1057
  - to: in-progress
    at: 2026-12-25T23:29:01Z
    by: agent-S-1057
  - to: done
    at: 2026-12-25T23:50:33Z
    by: agent-S-1057
stream: S-1057
tags: [cli]
touches: [flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go]
usage:
  source: log
  seconds: 1292
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 375
      output: 17211
      cache_read: 4033402
      cache_write: 231535
      cost: 2.7131
---
# T-4489 flai serve writes a container story's worktree pointers from the main checkout before its close-out and its record read, and gitPointers names no command

## Work

- Beside `gitPointers` in `flai/internal/serve/verifyjob_container.go`, add the repair: when the worktree's `.git` file, or the registration's `gitdir` or `commondir`, names anything but the main checkout's paths, write them from those paths (`storyGitDir`'s), without running git on what the container wrote. Refuse while any container of the story runs, with words that say so and name no command.
- Call it before the close-out job's first host step, and in `verifyPass.answer` (`flai/internal/serve/verifyjob.go`) before the verify record is read for a container story. Write to the job's log what each pointer named and what was written.
- Change `gitPointers`' words: the container changed the pointer during the job, and the next request puts it right. No `git worktree repair`.

## Done when

- [ ] Tests in `verifyjob_test.go` cover a pointer put right before the job, the repair refused while a container runs, and a change during the job still refused by `gitPointers`.
- [ ] No text in these files names `git worktree repair`.

## Notes

First layer: T-4490 calls the repair from the Rebase and resolve job.
