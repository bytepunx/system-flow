---
id: T-3799
type: task
nature: remediation
title: Close I-0439, naming the -f fix and the test that reproduces the cause
status: done
parent: S-0899
owner: alex
created: 2026-12-09T00:32:00Z
updated: 2026-12-09T00:56:02Z
transitions:
  - to: ready
    at: 2026-12-09T00:55:58Z
    by: agent-S-0899
  - to: in-progress
    at: 2026-12-09T00:55:58Z
    by: agent-S-0899
  - to: done
    at: 2026-12-09T00:56:02Z
    by: agent-S-0899
stream: S-0899
tags: [issues]
touches: [design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md, design/issues/summary.md]
after: [T-3798]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 231
      cache_read: 236689
      cache_write: 4561
      cost: 0.0885
---
# T-3799 Close I-0439, naming the -f fix and the test that reproduces the cause

## Work

In the story's worktree, run `flai issue close I-0439 --commit --reason "<reason>"`, the reason saying that T-3696 (S-0866) runs the test's zsh with `-f`, reading none of the host's startup files, and that T-3798 makes the test run its zsh against a `.zshenv` that prints terminal escapes, so dropping `-f` fails on any host. It writes the issue's file and `design/issues/summary.md` and commits them.

This task waits for T-3798: the reason names the test T-3798 writes, which must pass first.

## Done when

- I-0439's status is closed and its body ends with the reason.
- `design/issues/summary.md` no longer lists I-0439 as open.
- `flai check --strict` passes on the changed files.

## Notes
