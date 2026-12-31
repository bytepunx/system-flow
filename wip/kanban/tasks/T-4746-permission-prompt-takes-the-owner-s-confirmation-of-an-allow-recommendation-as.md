---
id: T-4746
type: task
nature: remediation
title: permission_prompt takes the owner's confirmation of an allow recommendation as their allow
status: done
parent: S-1100
owner: alex
created: 2026-12-30T13:29:11Z
updated: 2026-12-31T06:35:58Z
transitions:
  - to: ready
    at: 2026-12-31T06:35:52Z
    by: agent-S-1100
  - to: in-progress
    at: 2026-12-31T06:35:53Z
    by: agent-S-1100
  - to: done
    at: 2026-12-31T06:35:58Z
    by: agent-S-1100
stream: S-1100
tags: [cli]
touches: [flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go]
after: [T-4745]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models: []
---
# T-4746 permission_prompt takes the owner's confirmation of an allow recommendation as their allow

## Work

Waits for T-4745, whose first-word rule and lookup of a confirmed recommendation it reads.

- In `flai/internal/ask/ask.go`, have `answerOn` judge an owner's confirmation by the recommendation it confirms, looked up among the entries after the ask alone. A recommendation to allow lets the write through. A recommendation to refuse refuses it, and the reason given to the agent is the recommendation's words, not "Confirmed the recommendation of …".
- Pass over a confirmation whose recommendation is not found, or begins with neither word, as one an older flai wrote may. The write is then held as unanswered, the thread stays open, and the owner's later `allow` on it is taken. The refusal the agent gets says that the owner confirmed a recommendation that does not say allow or refuse, and that a plain `allow` on the thread is what lets the write through.
- Put the thread back to `open`, once, when its newest entry is a confirmation that is no answer: confirming set it to `answered`, so it no longer awaits the owner although the write still needs their `allow` (the orchestrator's first point on TH-1778, which alex confirmed). Cover it with a test.
- Take a confirmation from those who may answer today and from nobody else. The one `flai serve` writes after `orchestration.permissions.confirm_after` is never an answer, even when the story and the project name no owner.
- An owner's plain reply is read as before, by its own first word, and `ask` reads T-4745's rule in place of its own list.
- Say in the request's text that a recommendation on the thread begins with `allow` or `refuse`, and that the owner's confirmation of it answers the same way. Say in the reason a thread is resolved with that the owner confirmed whose recommendation.
- Bring the tool description in `flai/internal/mcpserver/permission.go` into line, for both of its forms, the held one and the one refused at once.

The changed request text means that a write asked by an older flai, and made again by this one, asks on a new thread once. The ADR records it.

## Done when

- A test reproduces TH-1687: the agent asks, the orchestrator recommends `allow`, the owner confirms with `threads.Confirm`, and the write goes through, both while it is held and when it is made again after the bound.
- Tests cover a confirmed `refuse`, which refuses with the recommendation's words.
- Tests cover a confirmation that is no answer: of a recommendation with neither word, by an agent that is not an owner, by `flai serve`'s timeout, and of a recommendation that stands only in the content the agent asks to write. In each the write is refused, the thread is `open` again with one entry asking for a plain `allow`, however often the write is made, and a later plain `allow` by the owner lets the same write through.
- The tests of a plain `allow`, a plain refusal, and an unanswered ask pass, changed only where the request's text is.
- `flai test` passes on the changed paths.

## Notes

**Handover, 2026-12-30.** alex moved S-1100 from `in-progress` to `ready` at 15:05:49Z while its agent ran, and gave no reason. The agent did not pull it again, and ended.

- This task's code and tests are committed on `story/S-1100`, and `flai test` passed on its paths. The task was never moved out of `backlog`.
- When the story is pulled again, move this task to `in-progress`, read that commit against Done when, and close it with `flai task done T-4746`, which also syncs the branch.
- ADR-0420 (T-4745) stays `proposed` until the operator answers TH-1778. Then accept it with `flai adr accept`. Do not reply on that thread.
- After that come T-4747 and T-4748, the close-out, the review of the diff, and the criteria. None of these has started.
- The narrative's Current state is older than this note: flai writes it only while the story is in progress or in review.

**Plan, 2026-12-31.** alex answered TH-1778 at 04:39:02Z, confirming the solution as built. Accepting ADR-0420 is now in T-4747's Work.
