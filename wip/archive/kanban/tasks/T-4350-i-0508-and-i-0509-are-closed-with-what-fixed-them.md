---
id: T-4350
type: task
nature: remediation
title: I-0508 and I-0509 are closed with what fixed them
status: done
parent: S-1024
owner: alex
created: 2026-12-20T22:03:40Z
updated: 2026-12-20T22:45:33Z
transitions:
  - to: ready
    at: 2026-12-20T22:44:55Z
    by: agent-S-1024
  - to: in-progress
    at: 2026-12-20T22:44:58Z
    by: agent-S-1024
  - to: done
    at: 2026-12-20T22:45:33Z
    by: agent-S-1024
stream: S-1024
tags: [flai, issues]
touches: [design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/I-0509-testastartwhosemcpservernevercomesfailspastthebound-reads-the-journal-before.md, design/issues/summary.md]
after: [T-4348, T-4349]
usage:
  source: log
  seconds: 35
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 3207
      cache_read: 1533463
      cache_write: 50932
      cost: 0.7361
---
# T-4350 I-0508 and I-0509 are closed with what fixed them

## Work

Close both issues with `flai issue close`, each with a reason that says what fixed it and what the stress run measured, from the Notes of the task that fixed it:

- I-0508, from T-4348: `TestAwaitWaitsForTheJobToEnd` waits for the goroutine that ends the job, so no `t.Errorf` comes during cleanup. Name the stress run's command, load, count, and its failures on main's test against none on the fixed test.
- I-0509, from T-4349: `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` waits for the failed journal entry before it counts. Name the same figures.

`flai issue close` writes `design/issues/summary.md` again.

Waits for T-4348 and T-4349: each reason quotes the fix and the measurements that task writes in its Notes.

## Done when

- I-0508 and I-0509 are closed, each with what fixed it and its stress run's figures.
- `design/issues/summary.md` no longer lists them.
- `flai check --strict` passes.

## Notes
