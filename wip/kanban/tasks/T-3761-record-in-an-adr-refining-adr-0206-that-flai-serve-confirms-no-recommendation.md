---
id: T-3761
type: task
nature: improvement
title: Record in an ADR refining ADR-0206 that flai serve confirms no recommendation whose act only the operator performs, and the design that follows
status: backlog
parent: S-0893
owner: alex
created: 2026-12-08T08:56:59Z
updated: 2026-12-08T08:56:59Z
transitions: []
stream: S-0893
tags: [flai, orchestration]
touches: [design/adrs/0342-flai-serve-confirms-no-recommendation-whose-act-only-the-operator-performs.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/project-manifest.md]
---
# T-3761 Record in an ADR refining ADR-0206 that flai serve confirms no recommendation whose act only the operator performs, and the design that follows

## Work

The story's goal asks for a fix proposed from I-0441's instance before it is built. This task writes that proposal down. It waits for nothing.

The instance is TH-1349. agent-S-0864 asked the operator to set `analysis.agent` back to harness `claude-code`. The orchestrator recommended that act and wrote "I change no files". flai serve confirmed it after 48h, started agent-S-0864 again, and the step failed the same way. TH-1350 then waited 14 hours for the operator.

The cause: `dueConfirmation` in `flai/internal/serve/confirm.go` skips only a recommendation marked for the operator alone. ADR-0206 item 4 keeps that mark for money and host changes. A manifest setting the operator must change by hand is neither, so nobody marked it.

The proposal has two parts:

1. **The opener's mark.** A story's agent or a planner may open a thread marked for the operator alone, with `thread_open` `operator_only` or `flai thread new --operator-only`. The mark writes a paragraph starting `For the operator alone:` in the opening entry, as ADR-0206 item 4 does in a recommendation. flai serve never confirms a recommendation on such a thread. The opener knows when its answer is an act only the operator can perform; agent-S-0864 wrote as much on TH-1349 and TH-1350.
2. **The orchestrator's mark, widened.** The orchestrator also marks a recommendation `operator_only` when the operator must carry out its act: a change that neither the orchestrator nor the asking agent will make once it is confirmed, such as a manifest setting that is the operator's (`analysis`, an agent, a permission, a host action), a settings page, or anything outside the repository.

Write the ADR (next free number, refining ADR-0206; rename the file in this task's touches if the number is taken). Add it to `design/adrs/README.md`. Update the confirmation section of `design/system/strategic-agents.md`, `flai serve` confirming in the operator's absence, so that it lists the opener's mark among what disqualifies a thread and states the widened rule. Update the `confirm_after` row in `design/system/project-manifest.md` the same way.

If the operator or the orchestrator answers on the plan's thread that one part should go, write only the other part and tell the story's agent which tasks to cancel.

## Done when

- The ADR is accepted, with its Context citing TH-1349, TH-1350, and I-0441, and is listed in `design/adrs/README.md`.
- `design/system/strategic-agents.md` and `design/system/project-manifest.md` describe both marks, and name the ADR.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
