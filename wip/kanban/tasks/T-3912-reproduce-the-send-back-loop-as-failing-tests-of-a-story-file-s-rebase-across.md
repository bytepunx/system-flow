---
id: T-3912
type: task
nature: remediation
title: Reproduce the send-back loop as failing tests of a story file's rebase across two send-backs and of the uncommitted send-back line
status: in-progress
parent: S-0922
owner: alex
created: 2026-12-09T17:36:19Z
updated: 2026-12-09T19:32:32Z
transitions:
  - to: ready
    at: 2026-12-09T19:32:31Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T19:32:32Z
    by: agent-S-0922
stream: S-0922
tags: [flai, accept, rebase]
touches: [flai/internal/storygit/sync_test.go, flai/cmd/accept_conflict_test.go]
---
# T-3912 Reproduce the send-back loop as failing tests of a story file's rebase across two send-backs and of the uncommitted send-back line

## Work

Write the failing tests the fixes turn green. It waits for nothing.

- In `flai/internal/storygit/sync_test.go`, with real git: a story branch whose commit appends a section to the end of its own story file under `wip/kanban/stories/`, rebased onto a main that appended two `- <ts>: moved to in-progress: <reason>` lines, one per send-back, at the end of the same file. Today the rebase stops on the story file (criterion 1). Mark it `t.Skip("S-0922: ...")` so the suite stays green until the merge lands.
- In `flai/cmd/accept_conflict_test.go`, beside the test that asserts the send-back's Notes text: after `flai accept` sends a story back on an unsettled rebase, `git status` in the main checkout lists the story file (and the send-back thread) uncommitted (criterion 2). Skip it the same way.
- Write in this task's Notes which part of the story file stops the rebase (the Notes tail, a front matter key, or both).

## Done when

- Both tests fail with their skips removed, each on the cause it names, and pass skipped.
- `flai test flai/internal/storygit flai/cmd` passes.

## Notes
