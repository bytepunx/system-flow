---
id: T-4785
type: task
nature: improvement
title: The merge queue's batch takes a doubled import out of each story it rebases
status: backlog
parent: S-1111
owner: alex
created: 2026-12-30T15:40:51Z
updated: 2026-12-30T15:40:51Z
transitions: []
stream: S-1111
tags: [cli, git]
touches: [flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go]
after: [T-4783]
---
# T-4785 The merge queue's batch takes a doubled import out of each story it rebases

## Work

Waits for T-4783, whose function it calls.

The batch rebases stories with its own code, not through `Sync`, so it needs the step too. Two stories of one batch can double an import between them with main holding neither.

Call the function in `rebase` in `flai/internal/mergequeue/batch.go`, after the changelogs, through a method shaped like `settleChangelogs` there. It compares against the batch's head the story was rebased onto, and commits on the rebased copy, never on the story's own branch.

## Done when

- [ ] A test shows two batched stories that add one import to one file at different places leave it there once on the batch, with both stories kept and their own branches unmoved
- [ ] A test shows a step that could not read a version is logged and the batch goes on
- [ ] A test shows a file written but not committed ends the build with an error that says what to do, as the changelogs' step does
- [ ] The tests of `./internal/mergequeue` pass, the real-git ones included, run with `flai test --suite integration-changed`

## Notes
