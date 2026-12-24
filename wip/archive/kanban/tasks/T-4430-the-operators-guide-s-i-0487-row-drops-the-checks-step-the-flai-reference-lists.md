---
id: T-4430
type: task
nature: improvement
title: The operators guide's I-0487 row drops the checks step, the flai reference lists the methods, and I-0487 records it
status: done
parent: S-1040
owner: alex
created: 2026-12-23T03:59:38Z
updated: 2026-12-24T22:13:02Z
transitions:
  - to: ready
    at: 2026-12-24T22:05:35Z
    by: agent-S-1040
  - to: in-progress
    at: 2026-12-24T22:05:37Z
    by: agent-S-1040
  - to: done
    at: 2026-12-24T22:13:02Z
    by: agent-S-1040
stream: S-1040
tags: [docs]
touches: [flai/cmd/serve_checks.go, docs/operators/index.md, docs/users/flai-reference.md, design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md]
after: [T-4428, T-4429]
usage:
  source: log
  seconds: 445
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 289
      output: 5577
      cache_read: 1621309
      cache_write: 54108
      cost: 0.7889
---
# T-4430 The operators guide's I-0487 row drops the checks step, the flai reference lists the methods, and I-0487 records it

## Work

Criterion 5. It waits for T-4428 and T-4429, which remove the step from the shell.

- `docs/operators/index.md`: drop `flai serve checks move` from the I-0487 row of [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell), and say where the buttons are.
- `docs/users/flai-reference.md` is generated from the command help: name the two methods in the help of `flai serve checks move` and `flai serve checks clear` (`flai/cmd/serve_checks.go`), then regenerate the reference with `scripts/flai-reference.sh`. Do not edit the reference by hand (TH-1586).
- Record on I-0487 that its checks step has buttons. Close it only if S-1030 placed `flai upgrade` and `flai migrate` elsewhere; otherwise leave it open, and keep `design/issues/summary.md` true.

## Done when

- The guide, the reference, and the issue say what the code does.
- The regenerated reference is what `scripts/flai-reference.sh` writes.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043. The reference regenerated from the help instead of edited, approved on TH-1586.
