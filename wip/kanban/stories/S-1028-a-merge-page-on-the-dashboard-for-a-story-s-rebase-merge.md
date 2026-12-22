---
id: S-1028
type: story
nature: improvement
title: A merge page on the dashboard for a story's rebase merge
status: backlog
owner: alex
created: 2026-12-22T13:57:36Z
updated: 2026-12-22T14:02:46Z
transitions: []
tags: [dashboard]
topics: [workflow]
touches: [flaiover/src, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, design/components/flaiover/src/lib/components/UpgradeRail.examples.json, flaiover/src/lib/merge.ts, flaiover/src/lib/merge.test.ts, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/api/merge/[id]/+server.ts", "flaiover/src/routes/api/merge/[id]/file/+server.ts", "flaiover/src/routes/api/merge/[id]/block/+server.ts", flaiover/src/routes/api/merge/merge.test.ts, flai/internal/workitem/boardview.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_merge.go, flai/internal/hostapi/board_merge_test.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1027]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 293
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 58
          output: 27739
          cache_read: 5386982
          cache_write: 247591
          cost: 3.6131
    - kind: orchestrator
      seconds: 72
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 216
          cache_read: 840801
          cache_write: 166143
          cost: 0.3744
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-22T13:57:36Z
  value: 150
  by: planner-S-1028
  at: 2026-12-22T14:01:50Z
forecast:
  duration: 2h30m
  delivery: 2026-12-23T08:15:00Z
  basis: "Adjusted from flai forecast's 5m (size 5 from 4 criteria and 1 folder touch): the story repeats S-1019's routes and S-1020's page, which took 1h to 1.25h, for a story's rebase merge, with the block view shared rather than written again, plus about 30m for the card field and live notice in flai, 30m for the card and review links, and 20m for the design and docs."
  by: planner-S-1028
  at: 2026-12-22T14:01:50Z
finalized:
  by: orchestrator
  at: 2026-12-22T14:02:46Z
---
# S-1028 A merge page on the dashboard for a story's rebase merge

## Goal

The operator sees and steers the merger's work on a story's rebase conflicts from the dashboard, as they do a template upgrade's on the Upgrade page.

S-1027 makes a story's rebase that stops on conflicts a rebase merge the merger works, on ADR-0398's block and decision model, and adds the host methods for it. This story gives it the merge UX that S-1027's criterion 2 named, split out on TH-1567 (D-0783).

## Acceptance criteria

- [ ] A merge page per story shows each conflicting file of its rebase merge, and for each block the base, main's, and the story's text and the merger's decision or open note, through the host methods S-1027 adds
- [ ] On a block the operator can talk to the merger, restore the block, or approve it, as on the Upgrade page; a block left open waits for the operator there
- [ ] The story's board card and its review page link the merge page while a rebase merge is open for the story
- [ ] The Upgrade page's block view is shared with the merge page rather than copied

## Tasks
- T-4363 Share the Upgrade page's block, file, and rail views with a story's rebase merge
- T-4364 Read and write a story's rebase merge from the dashboard's server through S-1027's host methods
- T-4365 Mark a story's open rebase merge on its board card and tell the dashboard as the merge changes
- T-4366 Add the merge page for a story's rebase merge, following it live
- T-4367 Link the merge page from the story's board card and its review page while a rebase merge is open
- T-4368 Describe the merge page in the dashboard's design and the users' guide

## Notes

Split from S-1027 on TH-1567, which the operator confirmed on 2026-12-22 (D-0783). After S-1027, whose host methods for a story's rebase merge this story reads. The Upgrade page is `flaiover/src/routes/template-upgrade/+page.svelte`, with `flaiover/src/lib/components/UpgradeBlock.svelte` and `flaiover/src/lib/upgrade.ts` (S-1020). The cost of delay input copies S-1027's, the operator's 1h lost per cycle.

### Planning

`after` names S-1027, kept as the operator declared it. This story reads four things S-1027 writes:

- the ADR that T-4357 writes, which names the host methods and the host action for a story's rebase merge;
- the session state under `.flai-cache/merge/S-nnnn/` that T-4358 writes, with its blocks and decisions;
- the host reads and writes that T-4359 adds in `flai/internal/hostapi/upgrade.go`;
- the merger's start in `flai/internal/serve/merger.go` (T-4360), whose work the page follows.

Touches, by where each came from:

- Declared by the operator, kept: `flaiover/src`, a folder. It stays because the operator declared it, and because the merge page may add components under `flaiover/src/lib/components` that no task can name until S-1027's ADR fixes the host methods' answers. The tasks name every file they are known to change. In the story's claim, the tasks' touches stand in for the folder.
- Design, criterion 4: the Upgrade page's model and block, file, and rail views, which S-1020 wrote and `design/system/flaiover-dashboard.md` § The Upgrade page (S-1020) describes. These are `flaiover/src/lib/upgrade.ts` and `UpgradeBlock.svelte`, `UpgradeFile.svelte`, and `UpgradeRail.svelte` under `flaiover/src/lib/components`, each with its test. Their examples under `design/components/flaiover/src/lib/components` change with their props, since `flai check` reports `components.examples`.
- Layout, criteria 1 and 2: the dashboard's server reaches flai through `flaiover/src/lib/server/repo.ts`. The Upgrade page's routes under `flaiover/src/routes/api/upgrade` have counterparts for a story under `flaiover/src/routes/api/merge/[id]`. The page is `flaiover/src/routes/merge/[id]/+page.svelte`, with its model in `flaiover/src/lib/merge.ts`.
- Layout, following live: the Upgrade page follows flai serve's `upgrade` notices from `flai/internal/serve/upgradewatch.go`. These pass through `flaiover/src/lib/server/agent.ts` and `events-socket.ts` to `flaiover/src/lib/events.ts`. No task of S-1027 sends a story merge's notices, so this story adds them there.
- Layout, criterion 3: the card's rebase step comes from `flai/internal/hostapi/board_rebase.go`, called in `hostapi.go`, on `flai/internal/workitem/boardview.go`'s card. An open merge gets a file of its own, `board_merge.go`. The dashboard side is `flaiover/src/lib/server/board.ts`, `BoardCard.svelte`, and `Review.svelte`, each with its test.
- Co-change: `design/system/flaiover-dashboard.md` (20% of the commits that changed `flaiover/src`) and `docs/users/flaiover.md` (15%). `flai touches suggest` also lists `flai/internal/hostapi/writes.go` and `writes_test.go`, and `flai/cmd/serve_actions.go`. They are left out: S-1027 adds the host methods and their host action, and this story adds neither.

Figures:

- Forecast 2h30m, adjusted from `flai forecast`'s 5m. That figure sizes the story at 5, from 4 criteria and 1 folder touch, which misses the work. The story repeats, for a story's rebase merge, the routes of S-1019 and the page of S-1020, which took 1h to 1.25h. The block view is shared rather than written again. On top of that come about 30m for the card's field and the live notice in flai, 30m for the card and review links, and 20m for the design and docs.
- Delivery 2026-12-23T08:15Z. This is `flai forecast`'s 05:45Z, at 13th in the pull order with an in-progress limit of 2, moved by the 2h25m the forecast grew.
- Cost of delay 150 USD a week, as `flai cod` works it out from the operator's 1h lost per 168h cycle at 150 USD an hour. It stands unadjusted: the input copies S-1027's, and the page delivers S-1027's split criterion.
