---
id: T-4786
type: task
nature: improvement
title: The design and the user guide say a rebase takes out a doubled import, and I-0599 is closed with what fixed it
status: done
parent: S-1111
owner: alex
created: 2026-12-30T15:40:58Z
updated: 2027-01-01T19:56:45Z
transitions:
  - to: ready
    at: 2027-01-01T19:55:37Z
    by: agent-S-1111
  - to: in-progress
    at: 2027-01-01T19:55:37Z
    by: agent-S-1111
  - to: done
    at: 2027-01-01T19:56:45Z
    by: agent-S-1111
stream: S-1111
tags: [docs, issues, template]
touches: [design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, template/root/design/conventions/delegation.md, design/conventions/delegation.md, template/CHANGELOG.md, design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md, design/issues/summary.md]
after: [T-4784, T-4785]
usage:
  source: log
  seconds: 68
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2127
      output: 11533
      cache_read: 1140474
      cache_write: 72518
      cost: 1.0474
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 23
          cache_read: 141146
          cache_write: 27370
          cost: 0.2158
---
# T-4786 The design and the user guide say a rebase takes out a doubled import, and I-0599 is closed with what fixed it

## Work

Waits for T-4784, whose report it describes, and for T-4785, so that the text is true of the merge queue too.

1. In `design/system/workflow.md`, under Branches and collisions, say in a paragraph of its own what each rebase does with an import both sides added, what it leaves alone, and link the ADR.
2. In the same file, the bullet on what the move to review needs sends the reader to ADR-0416 §6 for the differences that count as covered. Name the new ADR there too.
3. In the `flai stream sync` row of `design/system/flai-cli.md`, name the step after a clean rebase.
4. In `docs/users/flai.md`, add a list item after Changelogs that says what sync removes, the commit it makes, and the `imports` key, and that two imports of one module with different text are still yours to merge.
5. In `template/root/design/conventions/delegation.md`, the bullet on `git range-diff` lists the changes a sync makes that need no new review, such as the branch's changelog lines. Add the removal of an import that main and the branch both added. It is a baseline rule, so make the same change above the marker in `design/conventions/delegation.md` after it, and add a line under `## Unreleased` in `template/CHANGELOG.md`.
6. Close the issue with `flai issue close I-0599 --commit --reason`, naming this story and the ADR.

Step 5 comes from the orchestrator's recommendation on TH-1792. Without it, a story whose reviewed branch loses an import in a sync would need another review.

## Done when

- [ ] The three documents describe the step as T-4783, T-4784, and T-4785 built it
- [ ] `delegation.md` lists the removal among the changes that need no new review, with the same words in the template's copy and this repository's, and `template/CHANGELOG.md` says so
- [ ] I-0599 is closed with a reason that says what fixed it, and `summary.md` no longer lists it
- [ ] `flai check --strict` and the markdown lint pass

## Notes
