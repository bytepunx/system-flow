---
id: T-4357
type: task
nature: feature
title: Record the story rebase merge in an ADR that refines ADR-0398 and ADR-0313
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:52:27Z
updated: 2026-12-22T14:29:52Z
transitions:
  - to: ready
    at: 2026-12-22T13:58:10Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T13:58:10Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T14:29:52Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md]
usage:
  source: log
  seconds: 1902
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 154
      output: 9778
      cache_read: 2050063
      cache_write: 72777
      cost: 1.0081
---
# T-4357 Record the story rebase merge in an ADR that refines ADR-0398 and ADR-0313

## Work

S-1027 criterion 2, as the operator confirmed on TH-1567: option A, approval B, all four places, and the split. Write the decision with `flai adr new` before the code that follows it lands, so that every later task cites it.

- **What starts a merge.** A story's rebase onto main stops on conflicts that `resolvable` in `flai/internal/storygit/sync.go` cannot settle. This happens in four places: the agent's `flai stream sync` and `task_done`'s sync, the rebase-and-resolve job, the validating lane's state job, and `flai accept`.
- **The session.** flai records a rebase merge for the story under `.flai-cache/merge/S-nnnn/`. It keeps each conflicting path's three versions from the stop's index stages: base (stage 1), main (stage 2, ours in a rebase), and the story's commit being replayed (stage 3). It uses ADR-0398's block, decision, and conversation model, not a second one. A rebase that stops again on a later commit opens a new round of the same session.
- **The merger.** flai serve starts the merger, scoped to that story's worktree and its conflicting paths. It records each block with `resolve --note`, or `--open --note` for a block only the operator can settle. It answers a block's conversation with `--say`.
- **Approval B.** A file whose blocks are all merged, with none open, is approved at once. An open block waits for the operator. Once every file is approved, the rebase continues as ADR-0294's resume does. The story stays in, or returns to, in-progress, and its agent runs its close-out again.
- **Host action and fallback.** Name the host action that gates the merger's run on a story. Recommend one of its own, `rebase-merge`, off by default: `template-upgrade`'s consent text promises the merger works only in the upgrade worktree. While the merger cannot run, with no flai serve or the action off, each place keeps today's behaviour, as ADR-0398 §4 does for an upgrade.
- **What changes in ADR-0313 §6.** Its send-back on conflicts becomes starting the merger, under the fallback above.
- **The split.** The dashboard's merge page is a story of its own. This ADR names the host methods that page will read and write.

## Done when

- The ADR is accepted under `design/adrs/`, lists ADR-0398 and ADR-0313 in `refines`, and is indexed in `design/adrs/README.md`.
- It cites TH-1567 for each choice, and `flai check --strict` passes.

## Notes
