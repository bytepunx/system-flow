---
id: T-4297
type: task
nature: feature
title: "board.get gives a card in the validating lane its state job's current step: rebase, suites, cluster, or landing"
status: backlog
parent: S-1013
owner: alex
created: 2026-12-18T00:38:41Z
updated: 2026-12-18T00:38:41Z
transitions: []
stream: S-1013
tags: [cli, dashboard]
touches: [flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go]
---
# T-4297 board.get gives a card in the validating lane its state job's current step: rebase, suites, cluster, or landing

## Work

- `cardRebase` in `flai/internal/hostapi/board_rebase.go` reads `closeout.ReadStateJob`, but passes on only a `rebase` step. For a story in the lane, also give the card the job's current step and its kind: `rebase`, `suite` (naming the suite), `kluster` (naming `deploy` or `checks`), or `landing`. Use the form S-1012's state job records. Extend the card's field, or add one beside it, without changing what a card outside the lane gets today.
- The kind S-1012 records for the landing step is the one this reads (T-4290 of S-1012). If S-1012 records none, name the step `landing` once the job has passed and the story is still in the lane, and say so in the narrative's `## Decisions`.
- In `board_rebase_test.go`, write a state job record at each of the four steps for a story in `validating` on S-1011's fixture `flai/internal/workflow/testdata/validating-board.md`. Show what the card carries at each step. Show that a story in `review` gets what it got before.

This task waits for no other task. It waits for the story's `after`: S-1012, which records the state job's steps and its landing.

## Done when

- `flai test flai/internal/hostapi` passes, `flaiover-flai` included, since it selects `flai/internal/hostapi/`.
- The test shows the four steps on a card in the lane, and a card in review unchanged.

## Notes
