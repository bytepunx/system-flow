---
id: T-4786
type: task
nature: improvement
title: The design and the user guide say a rebase takes out a doubled import, and I-0599 is closed with what fixed it
status: backlog
parent: S-1111
owner: alex
created: 2026-12-30T15:40:58Z
updated: 2026-12-30T15:40:58Z
transitions: []
stream: S-1111
tags: [docs, issues]
touches: [design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md, design/issues/summary.md]
after: [T-4784, T-4785]
---
# T-4786 The design and the user guide say a rebase takes out a doubled import, and I-0599 is closed with what fixed it

## Work

Waits for T-4784, whose report it describes, and for T-4785, so that the text is true of the merge queue too.

1. In `design/system/workflow.md`, under Branches and collisions, say in a paragraph of its own what each rebase does with an import both sides added, what it leaves alone, and link the ADR.
2. In the `flai stream sync` row of `design/system/flai-cli.md`, name the step after a clean rebase.
3. In `docs/users/flai.md`, add a list item after Changelogs that says what sync removes, the commit it makes, and the `imports` key, and that two imports of one module with different text are still yours to merge.
4. Close the issue with `flai issue close I-0599 --commit --reason`, naming this story and the ADR.

## Done when

- [ ] The three documents describe the step as T-4783, T-4784, and T-4785 built it
- [ ] I-0599 is closed with a reason that says what fixed it, and `summary.md` no longer lists it
- [ ] `flai check --strict` and the markdown lint pass

## Notes
