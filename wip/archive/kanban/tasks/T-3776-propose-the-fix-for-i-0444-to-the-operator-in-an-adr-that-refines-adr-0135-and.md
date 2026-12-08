---
id: T-3776
type: task
nature: research
title: Propose the fix for I-0444 to the operator in an ADR that refines ADR-0135 and ADR-0156
status: done
parent: S-0888
owner: alex
created: 2026-12-08T08:58:50Z
updated: 2026-12-08T09:08:01Z
transitions:
  - to: ready
    at: 2026-12-08T09:03:18Z
    by: agent-S-0888
  - to: in-progress
    at: 2026-12-08T09:03:19Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T09:08:01Z
    by: agent-S-0888
stream: S-0888
tags: [verify, design]
touches: [design/adrs/README.md, design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md]
usage:
  source: log
  seconds: 100
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 641
      output: 21927
      cache_read: 4601686
      cache_write: 159182
      cost: 2.3263
---
# T-3776 Propose the fix for I-0444 to the operator in an ADR that refines ADR-0135 and ADR-0156

## Work

The story's goal asks for a fix proposed from I-0444's instances before any code is written. This task makes that proposal, asks the operator on a thread on S-0888, and records the answer in an ADR.

The cause, from the code in `flai/internal/verify/story.go`:

- `storyRun.sync`, ADR-0135's rule, passes over commits on main that change only `wip` paths the branch does not change. Every other commit fails the close-out's last check, and the close-out starts another round (ADR-0156 §1).
- `outsideWip`, ADR-0156 §2, leaves only `wip` paths out of main's new paths. `MainPathsSince` does the same for the acceptance's `verify_behind_main` (ADR-0291, ADR-0303).
- `reusable` reuses the tiers before the first tier main's new paths select, and runs that tier and every tier after it again.

So a commit of digest entries alone, which the curator writes after each acceptance (ADR-0199, ADR-0248), starts a round, and selects `markdown`, which sends back `flaiover`, `integration`, and `smoke` after it. S-0872's round 2 and S-0866's round 2 were started that way.

The fix to propose, recommended first:

1. **flai's folders, not `wip` alone.** The sync step, main's new paths for the reuse, and `MainPathsSince` leave out the folders flai writes, as ADR-0284 names them in `storygit.FlaiFolders`: the `wip` folder and the design folder's `digest`, `analysis`, and `issues`. Paths the branch changes itself stay in, as they do for `wip` today. The definition of done in `work-management.md` says the branch may lack commits that change only those folders.
2. **Only the tiers main's paths select run again.** A round reuses every tier main's new paths do not select, wherever it stands in the order, in place of "every tier after it runs again too". ADR-0156 §3 still holds, since every tier main's change can reach runs again on the head that goes to review.

The alternatives to name:

- Part 1 alone. It removes the rounds flai's folders start, but a sibling's acceptance of a design document still sends back `integration`.
- ADR-0303's overlap rule for every close-out's reuse, as ADR-0338 gives the rebase and resolve job. Its §7 and the "Every other close-out" bullet in `design/system/flai-cli.md` kept ADR-0156 §3 on purpose for a story going to review.

Ask on a thread on S-0888 with `thread_open`, the recommendation first. Wait for the answer. Then write the ADR with `flai adr new`, refining ADR-0135, ADR-0156, and ADR-0284, with I-0444's instances as its context and the answer as its decision, and accept it as the answer allows. `flai adr new` writes the index, `design/adrs/README.md`.

## Done when

- The operator has answered the thread on S-0888 that proposes the fix.
- An ADR records the decided fix, refines ADR-0135 and ADR-0156, and the ADR index lists it.
- The narrative's `## Decisions` names the thread, the answer, and the ADR.

## Notes
