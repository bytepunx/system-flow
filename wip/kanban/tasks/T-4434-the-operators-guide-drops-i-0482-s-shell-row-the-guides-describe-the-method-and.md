---
id: T-4434
type: task
nature: improvement
title: The operators guide drops I-0482's shell row, the guides describe the method and the section, and I-0482 is closed
status: done
parent: S-1041
owner: alex
created: 2026-12-23T04:00:13Z
updated: 2026-12-24T22:56:45Z
transitions:
  - to: ready
    at: 2026-12-24T22:45:56Z
    by: agent-S-1041
  - to: in-progress
    at: 2026-12-24T22:45:56Z
    by: agent-S-1041
  - to: done
    at: 2026-12-24T22:56:45Z
    by: agent-S-1041
stream: S-1041
tags: [docs]
touches: [docs/operators/index.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/users/flai.md, design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md, design/issues/summary.md, flai/cmd/serve_notify.go, design/system/workflow.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
after: [T-4432, T-4433]
usage:
  source: log
  seconds: 649
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 276
      output: 16936
      cache_read: 3601008
      cache_write: 169173
      cost: 2.0719
---
# T-4434 The operators guide drops I-0482's shell row, the guides describe the method and the section, and I-0482 is closed

## Work

Criterion 5. It waits for T-4432 and T-4433, which remove the step from the shell.

- `docs/operators/index.md`: drop the row "Set where reminders go" from [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell), and say where the section is.
- `docs/users/flai-reference.md`: list the methods. `docs/users/flaiover.md`: describe the section.
- Close I-0482 with `flai issue close`, which updates `design/issues/summary.md`.

## Done when

- The guides say what the code does, and I-0482 is closed.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
