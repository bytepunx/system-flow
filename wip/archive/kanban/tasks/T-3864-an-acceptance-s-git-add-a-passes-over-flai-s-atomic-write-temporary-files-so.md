---
id: T-3864
type: task
nature: remediation
title: An acceptance's git add -A passes over flai's atomic-write temporary files, so another writer's rename cannot stop its commit
status: done
parent: S-0902
owner: alex
created: 2026-12-09T05:07:03Z
updated: 2026-12-10T03:26:09Z
transitions:
  - to: ready
    at: 2026-12-10T03:05:06Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T03:05:06Z
    by: system-flow
  - to: done
    at: 2026-12-10T03:26:09Z
    by: agent-S-0902
stream: S-0902
tags: [flai, accept]
touches: [flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept.go]
after: [T-3857]
usage:
  source: log
  seconds: 1263
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 12608
      cache_read: 2577355
      cache_write: 156181
      cost: 1.6593
---
# T-3864 An acceptance's git add -A passes over flai's atomic-write temporary files, so another writer's rename cannot stop its commit

## Work

The measured instance of I-0391 (journal, 2026-11-29T01:55:40Z): `commit the acceptance of S-0853: git add -A: exit status 128, fatal: unable to stat 'wip/agents/.index.md.4263430667.tmp'`. `commitAcceptance` (`flai/cmd/accept.go:1115-1118`) and `commitSharedBeforeMerge` (`accept.go:1079-1084`) run `git add -A` with `addArgs` (`flai/cmd/accept_batch_dirty.go:48-58`) and no flai lock, and `storygit.RunPastIndexLock` retries only on git's `index.lock` message. Any atomic write in the tree by another process, the narrative index's or an item's, leaves a `.<base>.*.tmp` file that git lists and then cannot stat once it is renamed away. A lock cannot cover every writer, so the commit should not see these files at all.

Make `addArgs` exclude atomicfile's temporary files by pathspec, `:(exclude,glob)**/.*.tmp` or the pattern `atomicfile` gives, with `--` and `.` whenever it adds one, and use it in both `git add -A` calls. Check with git that an excluded pathspec keeps git from stating the file. Where it does not, retry the add once past an `unable to stat` of a file that matches the pattern, beside `RunPastIndexLock`.

Waits for T-3857, which makes docedit's temporary files take atomicfile's one name pattern, so that the one exclusion covers every flai writer.

## Done when

- [ ] Both acceptance `git add -A` calls leave out files matching atomicfile's temporary-file pattern.
- [ ] A test in `flai/cmd/accept_batch_dirty_test.go` stages a tree holding `wip/agents/.index.md.123.tmp` and an ordinary change, and finds the change staged and the temporary file not.
- [ ] A test reproduces the vanished temporary file, created after git lists the tree or removed before it stats, and the acceptance's add still succeeds.
- [ ] `scripts/flai-test.sh` passes for `flai/cmd`.

## Notes
