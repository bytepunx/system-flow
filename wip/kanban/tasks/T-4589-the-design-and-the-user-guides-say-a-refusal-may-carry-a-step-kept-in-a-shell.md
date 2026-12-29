---
id: T-4589
type: task
nature: remediation
title: The design and the user guides say a refusal may carry a step kept in a shell, and I-0562 is closed
status: done
parent: S-1071
owner: alex
created: 2026-12-28T23:39:55Z
updated: 2026-12-29T10:49:17Z
transitions:
  - to: ready
    at: 2026-12-29T10:48:57Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T10:48:57Z
    by: system-flow
  - to: done
    at: 2026-12-29T10:49:17Z
    by: agent-S-1071
stream: S-1071
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, design/issues/summary.md]
after: [T-4587, T-4588]
usage:
  source: log
  seconds: 20
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 125
      output: 2117
      cache_read: 434609
      cache_write: 27587
      cost: 0.3504
---
# T-4589 The design and the user guides say a refusal may carry a step kept in a shell, and I-0562 is closed

## Work

Describe what the other tasks built, in the present tense:

- `design/system/flai-cli.md`: the paragraph "On a refusal (S-1035)" gains the shell-only step, its constructor, the fatal event's `reason` and `guide`, and how `outcome` copies them. The table under "An agent refusal's actions", which S-1056 writes, says which rows carry the guide's reason, and the text after it says how a failed start keeps it.
- `design/system/flaiover-dashboard.md`: § Refusals (S-1036) gives the cases `refusalCase` now answers, the shell-only step under a refusal's buttons, and the two places that start an agent under "Where it shows". Inventory rows B43, B45, and B75 say that the refusal carries the guide's reason.
- `docs/users/flai.md`: the row on the variable `key_env` names, which S-1056 writes, says that the refusal carries the reason and the link to the guide.
- `docs/users/flaiover.md` § What a refusal shows: a refusal may show a step that stays in a shell beside its buttons, and a refused Start agent or Retry shows both.

The operators guide does not change: its rows are the source of the reasons.

Then close the issue with `flai issue close I-0562 --reason "<what fixed it>"`, naming S-1071, and commit the issue's file and `design/issues/summary.md`.

It waits for T-4587 and T-4588, since it describes what they built and the issue closes only once both are done.

## Done when

- Each document above says what the code does, and none says that a refusal carries only actions.
- `design/issues/summary.md` no longer lists I-0562, and its file has status closed with the reason.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1071.
