---
id: T-3716
type: task
nature: remediation
title: The design and the user guide say which forms keep pending edits and how
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:51:38Z
updated: 2026-12-05T20:05:48Z
transitions:
  - to: ready
    at: 2026-12-05T20:05:05Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T20:05:05Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:05:48Z
    by: agent-S-0871
stream: S-0871
tags: [flaiover, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3712, T-3713, T-3714, T-3715]
usage:
  source: log
  seconds: 43
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 7871
      cache_read: 1333557
      cache_write: 36821
      cost: 0.6621
---
# T-3716 The design and the user guide say which forms keep pending edits and how

## Work

T-3712 says in `design/system/flaiover-dashboard.md` § Forms read again (S-0574) and `docs/users/flaiover.md` § Editing a story or an epic how the story and epic editor keeps its edits. Extend both to the forms T-3713, T-3714, and T-3715 changed:

- In the design, name `$lib/formdraft` (T-3711) and the rule every data form follows: a form filled from a read rebases on each new read, and a form whose edits must outlive a reload of the page keeps a draft per project and form, dropped on save and on cancel. List the forms that keep a draft (item editor, new story, new ADR, document editor) and the one that only rebases (deploy settings), next to the strategic and host settings already named there.
- In the user guide, say where an operator finds their unsaved edits again after a reload: the item page opens the editor with them, the new story and new ADR forms and the document editor show them, and how to throw them away.

It waits for T-3712, which writes the item editor's part of both sections first, and for T-3713, T-3714, and T-3715, whose behaviour it describes.

## Done when

- Both sections name every form the story changed and what each keeps.
- `flai check --strict` and the markdown lint pass on the two paths.

## Notes
