---
id: T-3761
type: task
nature: improvement
title: Record in an ADR refining ADR-0206 that flai serve confirms no recommendation whose act only the operator performs, and the design that follows
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:56:59Z
updated: 2026-12-08T11:17:49Z
transitions:
  - to: ready
    at: 2026-12-08T11:08:10Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:08:10Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:17:49Z
    by: agent-S-0893
stream: S-0893
tags: [flai, orchestration]
touches: [design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/project-manifest.md]
usage:
  source: log
  seconds: 579
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 32
      output: 165
      cache_read: 1082522
      cache_write: 61598
      cost: 0.4486
---
# T-3761 Record in an ADR refining ADR-0206 that flai serve confirms no recommendation whose act only the operator performs, and the design that follows

## Work

The story's goal asks for a fix proposed from I-0441's instance before it is built. The story's agent wrote that proposal as ADR-0345, `proposed`, refining ADR-0206, before this task's layer ran: it waits on the operator's answer on TH-1378 (D-0430). This task commits it and brings the living design in step. It waits for nothing.

The instance is TH-1349. agent-S-0864 asked the operator to set `analysis.agent` back to harness `claude-code`. The orchestrator recommended that act and wrote "I change no files". flai serve confirmed it after 48h, started agent-S-0864 again, and the step failed the same way. TH-1350 then waited 14 hours for the operator.

The proposal has two parts:

1. **The opener's mark.** A story's agent or a planner may open a thread marked for the operator alone, with `thread_open` `operator_only` or `flai thread new --operator-only`. The mark writes a paragraph starting `For the operator alone:` at the end of the opening entry. flai serve never confirms a recommendation on such a thread.
2. **The orchestrator's mark, widened.** The orchestrator also marks a recommendation `operator_only` when only the operator can carry out its act.

Update the confirmation section of `design/system/strategic-agents.md`, `flai serve` confirming in the operator's absence, so that it lists the opener's mark among what disqualifies a thread and states the widened rule. Update the `confirm_after` row in `design/system/project-manifest.md` the same way. Link ADR-0345 from both.

## Done when

- ADR-0345 is in `design/adrs/README.md`, `proposed` until TH-1378 is answered.
- `design/system/strategic-agents.md` and `design/system/project-manifest.md` describe both marks, and name ADR-0345.
- `flai test` passes on the changed files.

## Notes
