---
id: T-4745
type: task
nature: remediation
title: A recommendation on a permission thread begins with allow or refuse, by an ADR, and threads finds the one a confirmation confirms
status: done
parent: S-1100
owner: alex
created: 2026-12-30T13:28:53Z
updated: 2026-12-30T15:07:51Z
transitions:
  - to: ready
    at: 2026-12-30T14:59:38Z
    by: agent-S-1100
  - to: in-progress
    at: 2026-12-30T14:59:40Z
    by: agent-S-1100
  - to: done
    at: 2026-12-30T15:07:50Z
    by: agent-S-1100
stream: S-1100
tags: [cli]
touches: [design/adrs/README.md, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/threads/threads.go, design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md]
usage:
  source: log
  seconds: 490
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 284
      output: 9586
      cache_read: 1213469
      cache_write: 106750
      cost: 1.2895
    - model: claude-sonnet-5-6
      input: 33
      output: 17812
      cache_read: 1169781
      cache_write: 157813
      cost: 0.6897
---
# T-4745 A recommendation on a permission thread begins with allow or refuse, by an ADR, and threads finds the one a confirmation confirms

## Work

Waits for no task: the next one reads what this one exports.

- Write the ADR with `flai adr new`, refining ADR-0097 and ADR-0090, on what the operator confirmed on the plan's thread. It says that the owner's confirmation of a recommendation on a permission thread is their answer, and that the recommendation's first word decides it. It says that a recommendation there begins with `allow` or `refuse`, and that a confirmation of any other is no answer. Accept it only once the operator has confirmed the plan.
- In a new `flai/internal/threads/permission.go`, tell a permission thread from any other by its title, `Allow <tool> <path>?`, and by its opening entry, which begins as `ask.Request.Text` begins it: `<opener> asks to <tool>`. A thread that only happens to be titled `Allow the build to run?` is not one.
- Export there the rule that reads an answer's first word as an allow, a refusal, or neither. The allow words are those `flai/internal/ask/ask.go` has today. The refuse words are `refuse`, `deny`, and `no`. Read a first word in code or bold marks, such as `` `allow` ``, as the word. The next task has `ask` read this rule and drops its own list.
- In `ReplyWith`, refuse a recommendation on a permission thread whose first word is in neither list. The error says to begin it with `allow` or `refuse`, and why: the owner's confirmation takes that word as their answer.
- Export a function that gives the recommendation a confirmation entry confirms: the one with the time and the author the confirmation names, among the entries after a given index. The index matters. The opening entry shows the content the agent would write, and that content can hold lines that read as a recommendation.

`flai/internal/serve/confirm.go` and `flai/internal/digest/answer.go` match the title loosely on their own, to leave these threads out. Leave both as they are.

## Done when

- A recommendation beginning `allow`, `` `allow`: … ``, or `refuse` is written on a permission thread, and its status stays as it was.
- One beginning `` Recommended for alex: reply `allow` ``, as on TH-1687, is refused, and the thread's file is unchanged.
- A plain reply on a permission thread, and a recommendation on any other thread, one titled `Allow the build to run?` among them, are written as before.
- The recommendation of a confirmation is found by its time and author when a second recommendation precedes it. None is found when the confirmation names none on the thread, or names one before the given index, inside the opening entry's content.
- The ADR is in `design/adrs/README.md`.
- `flai test` passes on the changed paths.

## Notes
