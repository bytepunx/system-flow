---
id: T-4744
type: task
nature: improvement
title: I-0561 is closed with what fixed it, and I-0566, the same finding met by other stories' close-outs, with it
status: done
parent: S-1099
owner: alex
created: 2026-12-30T13:23:06Z
updated: 2026-12-31T05:23:16Z
transitions:
  - to: ready
    at: 2026-12-31T05:13:32Z
    by: agent-S-1099
  - to: in-progress
    at: 2026-12-31T05:13:33Z
    by: agent-S-1099
  - to: done
    at: 2026-12-31T05:23:16Z
    by: agent-S-1099
stream: S-1099
tags: [cli]
touches: [design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [T-4741, T-4742]
usage:
  source: log
  seconds: 583
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 157
      output: 6022
      cache_read: 1077886
      cache_write: 54733
      cost: 0.7745
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 21
          cache_read: 129741
          cache_write: 28327
          cost: 0.2003
---
# T-4744 I-0561 is closed with what fixed it, and I-0566, the same finding met by other stories' close-outs, with it

## Work

Waits for T-4741 and T-4742, whose fixes and ADR the reasons name.

- Close I-0561 with `flai issue close I-0561 --reason`, naming the ADR and the test that reproduces the cause. Say that its second instance, S-1076's send-back, has the cause S-1097 remediates too.
- Name in that reason the two digest entries the story outdates, so that the curator brings them up to date: D-0804, which tells agents not to write a new field on its own story, and D-0807, which tells them to raise `keptVersion` for one.
- Close I-0566 the same way. Its six occurrences are `evidence` met by the close-outs of stories whose trees lacked it, which a scoped check now leaves out. Leave it open if the answer on the plan's thread says so.

## Done when

- I-0561 is closed, with a reason that says what fixed it and names D-0804 and D-0807.
- I-0566 is closed as the same cause, or the narrative says why it stays open.
- `design/issues/summary.md` agrees with the issues, as `flai check --strict` finds.

## Notes
