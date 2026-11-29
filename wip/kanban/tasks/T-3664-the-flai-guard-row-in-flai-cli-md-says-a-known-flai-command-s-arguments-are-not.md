---
id: T-3664
type: task
nature: remediation
title: The flai guard row in flai-cli.md says a known flai command's arguments are not programs, and I-0426 is closed
status: done
parent: S-0858
owner: alex
created: 2026-11-29T07:38:14Z
updated: 2026-11-29T07:51:08Z
transitions:
  - to: ready
    at: 2026-11-29T07:50:21Z
    by: agent-S-0858
  - to: in-progress
    at: 2026-11-29T07:50:22Z
    by: agent-S-0858
  - to: done
    at: 2026-11-29T07:51:08Z
    by: agent-S-0858
stream: S-0858
tags: [flai, guard, docs]
touches: [design/system/flai-cli.md]
after: [T-3663]
usage:
  source: log
  seconds: 46
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 1310
      cache_read: 1447659
      cache_write: 14440
      cost: 0.4313
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 10
          cache_read: 31655
          cache_write: 686
          cost: 0.0104
---
# T-3664 The flai guard row in flai-cli.md says a known flai command's arguments are not programs, and I-0426 is closed

## Work

In the `flai guard` row of `design/system/flai-cli.md`, after the sentence that says `internal/guard` "looks at every word of each, not only the first", add one sentence, in the present tense, saying that the words after flai run with a command the guard knows are flai's arguments, not programs, so a flag value such as `--topic git` is not read as git, and that the words after `flai kluster exec`'s `--` are still checked as a command (S-0858, I-0426). Keep the rest of the row as it is.

Then close the issue: `flai issue close I-0426 --reason "<what fixed it>"`, naming T-3663's change to `Guard.refuse` in `flai/internal/guard/guard_refusals.go` and its tests.

It waits for T-3663: the sentence describes, and the close names, the rule T-3663 lands.

## Done when

- The `flai guard` row states the rule, and `flai test design/system/flai-cli.md` passes the markdown lint.
- `flai issue list` no longer lists I-0426 as open, and its close reason names the fix.

## Notes
