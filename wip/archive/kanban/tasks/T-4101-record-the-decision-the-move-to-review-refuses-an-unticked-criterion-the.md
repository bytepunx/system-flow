---
id: T-4101
type: task
nature: remediation
title: "Record the decision: the move to review refuses an unticked criterion the operator has not waived"
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:04Z
updated: 2026-12-15T20:32:14Z
transitions:
  - to: ready
    at: 2026-12-15T20:30:10Z
    by: system-flow
  - to: in-progress
    at: 2026-12-15T20:30:11Z
    by: system-flow
  - to: done
    at: 2026-12-15T20:32:14Z
    by: agent-S-0969
stream: S-0969
tags: [cli, dashboard]
touches: [design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md, design/adrs/0089-acceptance-criteria-are-ticked-through-flai-by-number-by-the-story-s-agent-once.md, design/adrs/README.md, design/system/workflow.md, design/system/work-hierarchy.md, design/system/kluster.md]
usage:
  source: log
  seconds: 123
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1723
      output: 18344
      cache_read: 2387580
      cache_write: 127914
      cost: 1.8722
---
# T-4101 Record the decision: the move to review refuses an unticked criterion the operator has not waived

## Work

Write the ADR with `flai adr new`, titled "The move to review refuses an unticked criterion the operator has not waived", superseding ADR-0089 §4 (warn at review, never refuse). Set ADR-0089's `superseded_by` to it; the index `design/adrs/README.md` is generated. The number may not be 0379 when this runs: the task's touches follow the file `flai adr new` writes.

Decide and record in it:

- The move of a story to review refuses while a criterion is unticked and not waived, whoever moves it. The move to done keeps refusing an unticked criterion, waived or not: a waiver lets a story into review, where the operator verifies and ticks it.
- A waiver is the operator's explicit approval to leave one criterion unticked at review. It is recorded on the story: the criterion, by its text so a renumbering does not move it, who waived it, when, and why. Choose where it lives (a front matter block, or a mark on the criterion's line) and say why.
- Who waives: the operator only, through `flai criteria waive <story> <n>... --reason "<why>"` in the operator's own shell and the dashboard's host action `item.criteria`. No MCP tool waives. `flai guard` refuses the command to every session `flai serve` started, every sub-agent, and every strategic role, the orchestrator included. `flai criteria unwaive` removes one.
- What a story's agent does with a criterion it cannot verify: leaves it unticked, says why in the story's notes, and asks the operator on a thread on the story, opened `operator_only`, naming each criterion and why, then ends as for any question. `operator_only` keeps `flai serve` from confirming an orchestrator recommendation in the operator's place (ADR-0345).
- The rule's words: `criteria-ticked` keeps its refusal at done; its refusal at review names the criteria left and says to tick each verified one or ask the operator to waive it. A project's workflow file that sets `severity: warn` on the move to review keeps today's warning.

Update `design/system/workflow.md` § Transitions and who makes them (the in-progress to review row, and the rule tables) and § Definition of done where it speaks of unticked criteria. When the waiver lives in front matter, add its row to `design/system/work-hierarchy.md` § Front matter schema.

Waits for nothing: the tasks after it build what it decides.

## Done when

- The ADR is accepted with `flai adr accept`, supersedes ADR-0089's §4, and names the waiver's record, who may waive, and the agent's ask.
- ADR-0089's `superseded_by` names it, and the ADR index is current.
- `design/system/workflow.md` describes the refusal at review and the waiver; `work-hierarchy.md` names the waiver's field if it is one.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
