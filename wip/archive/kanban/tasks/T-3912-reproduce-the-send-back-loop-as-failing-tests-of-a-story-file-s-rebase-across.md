---
id: T-3912
type: task
nature: remediation
title: Reproduce the send-back loop as failing tests of a story file's rebase across two send-backs and of the uncommitted send-back line
status: done
parent: S-0922
owner: alex
created: 2026-12-09T17:36:19Z
updated: 2026-12-09T20:11:23Z
transitions:
  - to: ready
    at: 2026-12-09T19:32:31Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T19:32:32Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T20:11:23Z
    by: agent-S-0922
stream: S-0922
tags: [flai, accept, rebase]
touches: [flai/internal/storygit/sync_test.go, flai/cmd/accept_conflict_test.go]
usage:
  source: log
  seconds: 2331
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 376
      output: 31995
      cache_read: 5225679
      cache_write: 434881
      cost: 3.9858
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

- Tests: `TestSyncSettlesAStoryFileWhoseMainSideAddsOnlyFlaisSendBackLines` (storygit, real git, so it runs in the integration tier only) and `TestASendBackCommitsWhatItWritesToTheMainCheckout` (cmd). Main's side of the storygit test is made by the real `repo.Transition`, sent back twice by `SentBackAuthor`.
- Without their skips: the sync stops with `Conflicts:[wip/kanban/stories/S-0001-story-s-0001.md]`; after the send-back the main checkout lists the story file, the epic that followed it, `wip/agents/index.md`, and the untracked thread file.
- What stops the rebase is the Notes tail alone: one hunk after the last Notes line, main's two move lines against the branch's appended section. Main's front matter (`updated:`, `transitions:`) merges cleanly, since the branch does not change it. A branch that also rewrote those keys would conflict there too; this was reasoned, not observed.
