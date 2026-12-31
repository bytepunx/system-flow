---
id: ADR-0424
title: "flai check passes over a work item's unknown field that main or the item's own story branch knows"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0311]
---

# ADR-0424 flai check passes over a work item's unknown field that main or the item's own story branch knows

## Context

A work item lives in the main checkout's `wip/`, and every checkout's flai reads it there (ADR-0019). `flai check` reports a front-matter field the running flai does not know as the error `item.unknown-field`, so that a misspelled field is caught (S-0181).

A story that adds a field therefore could not use it on its own item. Only its own branch's flai knew the field, and the error stood on main for every other flai (I-0561):

- The merge queue's preflight and the validating lane hold on any error on main. ADR-0311 checks main again with the flai main builds, which does not know the field either, so the story that would teach main the field could not land.
- Other stories' close-outs met the error as a note outside the story, and recorded it as an issue (I-0566).

The field names each flai knows are in the repository: `internal/workitem/front-matter-fields.txt` under the flai sub-project, which a test keeps equal to the code. The operator confirmed this decision on TH-1777.

## Decision

`flai check` makes an `item.unknown-field` on a work item advisory, a warning `--strict` passes over, when main's flai or the flai of the item's own story branch knows the field, and leaves it an error otherwise. It is advisory when one of these holds:

1. Main's head names the field on the `item:` line of its fields file, `internal/workitem/front-matter-fields.txt` under the path of the manifest's `flai` sub-project.
2. The branch of the item's own story, `story/S-nnnn`, names it in its fields file. An item's own story is the story itself, or a task's parent. An epic has none.
3. There is no such branch, as in CI's clone, and the story is in a state of kind `active` or `waiting`.
4. The story is cancelled, archived or not, with or without its branch.

The finding is an error in every other case. Among them:

- No fields file names the field.
- Only another story's branch names it.
- The project's manifest names no `flai` sub-project, or main has no fields file.
- git cannot read main's fields file, or the branch's.

What follows from the finding being advisory:

- The finding keeps its rule name. Its message names the tree that knows the field, or says why it is advisory without one.
- A check scoped to another story leaves the advisory finding out, so no close-out records an issue for it. An error on another story's item stays a note, as before.
- The check of `flai check`, of `flai verify`, and of the preflight decide alike.
- git runs for this only when an item carries an unknown field.

Unknown fields of threads, issues, and conversations stay errors.

## Consequences

- A story can use the field it adds on its own item and its own tasks from the commit that adds the field to its branch, and lands as any story does.
- A misspelled field is still an error on a host that has the story's branch.
- In a clone without story branches, a misspelled field on a story in progress or waiting is only advisory. The host's own check catches it.
- An unknown field on a cancelled story is never an error, so a misspelling there goes unreported as one.
- A host gains this with the flai that carries it. Until then a story waits for the release, as before.

## Alternatives considered

- **Wait for the release.** A story never uses its new field on its own item. It needs no code, but it rests on each agent remembering the rule, and the field's first use waits for a release.
- **Make every unknown field advisory.** It removes the hold, and hides every misspelled field.
- **Keep a story's own copy of its item on its branch.** Only the branch's flai would read the field. ADR-0019 keeps one copy of `wip/`, in the main checkout, so that the board has one truth.
