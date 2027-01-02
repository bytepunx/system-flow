---
id: T-4785
type: task
nature: improvement
title: The merge queue's batch takes a doubled import out of each story it rebases
status: done
parent: S-1111
owner: alex
created: 2026-12-30T15:40:51Z
updated: 2027-01-01T19:55:34Z
transitions:
  - to: ready
    at: 2027-01-01T19:49:07Z
    by: agent-S-1111
  - to: in-progress
    at: 2027-01-01T19:49:07Z
    by: agent-S-1111
  - to: done
    at: 2027-01-01T19:55:34Z
    by: agent-S-1111
stream: S-1111
tags: [cli, git]
touches: [flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go]
after: [T-4783]
usage:
  source: log
  seconds: 387
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 700
      output: 3799
      cache_read: 375637
      cache_write: 23885
      cost: 0.345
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
