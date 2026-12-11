---
id: T-3949
type: task
nature: remediation
title: Pass the integration tests macOS's CI has not reached yet
status: done
parent: S-0928
owner: alex
created: 2026-12-11T01:26:21Z
updated: 2026-12-11T01:28:54Z
transitions:
  - to: ready
    at: 2026-12-11T01:26:43Z
    by: agent-S-0928
  - to: in-progress
    at: 2026-12-11T01:26:43Z
    by: agent-S-0928
  - to: done
    at: 2026-12-11T01:28:54Z
    by: agent-S-0928
stream: S-0928
tags: []
touches: [flai/cmd/verify.go, flai/cmd/verify_test.go, flai/internal/storygit/mounts_test.go]
usage:
  source: log
  seconds: 131
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 669
      cache_read: 301617
      cache_write: 8251
      cost: 0.1397
---
# T-3949 Pass the integration tests macOS's CI has not reached yet

## Work

With `TMPDIR` a symlink, three integration tests fail that CI's macOS job does not reach while its behavior tests fail before them: `TestSyncRefusesInAStorysContainer`, `TestTaskDoneRefusesInAStorysContainer`, and `TestAWorktreeWithoutItsRegistrationIsNotARepository`. The first two find that `pathWithin` compares a path git resolved with one it did not, so the refusal in a story's container fails open behind a symlink. The third compares the test's own spelling of a path with git's.

## Done when

- The whole Go suite, without `-short` and without the paid gateway tests, passes with `TMPDIR` a symlink to a folder.
- A test of `pathWithin` across a symlink fails without the change.

## Notes
