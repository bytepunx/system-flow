---
id: T-4612
type: task
nature: remediation
title: The two failing labs set git's identity in the repository they make, and the whole Go suite passes with no git identity on the host
status: done
parent: S-1076
owner: alex
created: 2026-12-29T00:47:55Z
updated: 2026-12-29T01:24:58Z
transitions:
  - to: ready
    at: 2026-12-29T01:08:56Z
    by: agent-S-1076
  - to: in-progress
    at: 2026-12-29T01:08:58Z
    by: agent-S-1076
  - to: done
    at: 2026-12-29T01:24:58Z
    by: agent-S-1076
stream: S-1076
tags: [cli, ci]
touches: [flai/internal/serve/landsync_test.go, flai/cmd/design_test.go]
usage:
  source: log
  seconds: 960
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 190
      output: 11836
      cache_read: 2774788
      cache_write: 87232
      cost: 1.3494
---
# T-4612 The two failing labs set git's identity in the repository they make, and the whole Go suite passes with no git identity on the host

## Work

Give each lab's repository its own identity, right after its `git init` and before its first commit:

- `landSyncLab` in `flai/internal/serve/landsync_test.go`: `user.name`, `user.email`, and `commit.gpgsign false`, as `goStopLab` in `resolvejob_test.go` sets them. The story's worktree shares the repository's configuration, so the lab's in-process `flai stream sync` finds a committer.
- `designGitProject` in `flai/cmd/design_test.go`: `user.name` and `user.email`, as `branch_relative_test.go` sets them with `gitIn`.

Set it in the repository, not with `flai/internal/gittest`: its helpers call `t.Setenv`, which a parallel test cannot use, and both tests are parallel.

Then run what CI runs, from `flai/`:

```sh
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null go test -count=1 -timeout 30m ./...
```

Run it with `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`, `GIT_COMMITTER_NAME`, `GIT_COMMITTER_EMAIL`, and `EMAIL` unset, so that the environment hides nothing. Fix every other test that fails only for want of an identity, in the same way, and widen this task's touches with each file. For a test that fails in both runs, with and without the host's identity, the cause is another: name it in the narrative and leave it.

This task waits for none.

## Done when

- The three tests named in the story pass with the two variables set to `/dev/null`.
- The whole suite passes with them set, or each failure left also fails with the host's identity and is named in the narrative.
- The narrative names each other test this task fixed, or says there was none.

## Notes

Drafted by planner-S-1076. The planner could not run the suite, so whether other tests fail is not known; I-0558 names only these three from the CI runs of 1.136.2 and 1.136.3.
