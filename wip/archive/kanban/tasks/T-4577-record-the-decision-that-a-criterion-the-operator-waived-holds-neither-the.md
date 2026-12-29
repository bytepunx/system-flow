---
id: T-4577
type: task
nature: remediation
title: Record the decision that a criterion the operator waived holds neither the acceptance nor the validating lane
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:07Z
updated: 2026-12-29T06:22:42Z
transitions:
  - to: ready
    at: 2026-12-29T06:21:41Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T06:21:43Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T06:22:41Z
    by: agent-S-1070
stream: S-1070
tags: [cli, dashboard]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/work-hierarchy.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md]
usage:
  source: log
  seconds: 58
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 93
      output: 3322
      cache_read: 930805
      cache_write: 38460
      cost: 0.4987
    - model: claude-sonnet-5-6
      input: 94
      output: 42956
      cache_read: 5289999
      cache_write: 585502
      cost: 2.4225
---
# T-4577 Record the decision that a criterion the operator waived holds neither the acceptance nor the validating lane

## Work

Today's behaviour is a recorded decision, not a slip: ADR-0379 item 6 has the move to done refuse every unticked criterion, waived or not. The operator reverses that in this story. Write the ADR with `flai adr new`, with `--refines ADR-0379,ADR-0093` and `--status accepted`. It replaces ADR-0379's item 6 and the rejected alternative of a waiver that also passes done. The rest of ADR-0379 stands, so the code and documents that cite it stay right.

Decide in it:

- A criterion is satisfied when it is ticked, or unticked and waived by the operator. An unticked criterion with no live waiver still refuses every acceptance.
- Where that holds: `criteria-ticked` on every transition, the one into a state of the `accepted` kind included; the acceptance preview; the approval for the validating lane and the lane's landing; the merge queue; the orchestrator's acceptance and enqueue; and `flai check`'s `story.unchecked` on a done story.
- A waiver does not tick the box. The story keeps the box unticked and the waiver beside it, in review, when done, and in the archive.
- The orchestrator's evidence (ADR-0093) needs no item for a waived criterion. Its verifier checks the ticked ones. The same holds for a formula's instance.
- What ends a waiver is unchanged: rewording the criterion, or `flai criteria unwaive`. The story is then held again, in the lane too.
- A waiver recorded before this change counts as one recorded after it.
- Only the operator waives, as now.

Name in its consequences that an older flai still reports `story.unchecked` on a story accepted with a waiver.

Update the living design in the present tense:

- `design/system/workflow.md`: § A criterion the operator waives (What it passes), § Definition of done, and the `criteria-ticked` row of the rules table.
- `design/system/work-hierarchy.md`: what `waivers` approves, in the prose and in the schema's comment.
- `design/system/strategic-agents.md` § Accepting a story: the row on ticked criteria, the evidence paragraph, and the sentence on the other blockers.
- `design/system/flai-cli.md`: the rows of `flai check`, `flai queue`, `flai accept`, and `flai criteria`, where they say a criterion must be ticked.

It waits for no other task: the others build what it decides.

## Done when

- The ADR is accepted, refines ADR-0379 and ADR-0093, and states each point above. The ADR index lists it.
- No section of the four design documents still says that a waived criterion must be ticked before the acceptance.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1070.
