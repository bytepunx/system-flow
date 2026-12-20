---
id: S-1022
type: story
nature: feature
title: On the Upgrade page, a collapsible block under each deep pink, red, and orange section restores, approves, or discusses it with the merger, and a settled block turns gold
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:39:44Z
updated: 2026-12-20T08:14:02Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:29Z
    by: alex
  - to: in-progress
    at: 2026-12-20T07:25:23Z
    by: agent-S-1022
  - to: review
    at: 2026-12-20T08:10:53Z
    by: agent-S-1022
  - to: validating
    at: 2026-12-20T08:13:14Z
    by: flai
  - to: done
    at: 2026-12-20T08:14:02Z
    by: orchestrator
tags: [dashboard, template]
topics: [template, dashboard, sveltekit]
touches: [flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, flaiover/src/routes/api/upgrade/block/+server.ts, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/server/repo.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/components/flaiover/src/lib/components/UpgradeRail.examples.json, flaiover/src/routes/api/upgrade/upgrade.test.ts, flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts]
after: [S-1020, S-1021]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2763
  priced_by: harness
  turns:
    - day: 2026-12-20
      ceremony: 1
      work: 56
  subagents:
    - type: general-purpose
      runs: 3
      calls: 134
      cost: 7.0584
      last: 2026-12-20T07:47:24Z
  models:
    - model: claude-opus-5-5
      input: 398
      output: 171836
      cache_read: 30269021
      cache_write: 733055
      cost: 14.0862
  strategic:
    - kind: orchestrator
      seconds: 93
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 297
          cache_read: 1054322
          cache_write: 123445
          cost: 0.4351
        - model: claude-sonnet-5-5
          input: 4
          output: 32
          cache_read: 13713
          cache_write: 34566
          cost: 0.0409
cost_of_delay:
  value: 40.91
  by: planner-E-0042
  at: 2026-12-19T19:48:51Z
forecast:
  duration: 45m
  delivery: 2026-12-20T08:16:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-20T07:24:56Z
finalized:
  by: alex
  at: 2026-12-19T19:53:08Z
---
# S-1022 On the Upgrade page, a collapsible block under each deep pink, red, and orange section restores, approves, or discusses it with the merger, and a settled block turns gold

## Goal

The operator settles an upgrade's hard sections where they read them, as on a code review page: beneath each deep pink, red, or orange section a block folds open with buttons to restore the original, approve the erasure, or discuss the merge, and a conversation with the merger, so the two finish each change together. A settled block turns gold.

## Acceptance criteria

- [x] Beneath each run of deep pink, red, or orange lines in the file in view, a collapsible block shows the base, template, and project text it came from and the merger's note
- [x] The block offers the actions its class allows, as S-1021 runs them: Restore original, Approve erasure (or Approve merge for a conflict), and Discuss, each disabled while the host action is off, naming it
- [x] Discuss opens the block's conversation: the operator writes an entry, the merger's replies appear as they come from `flai serve`'s notifications, and the block's lines change on the page when the merger rewrites them
- [x] A settled block folds closed and its lines show gold; a file whose blocks are all settled says so in the rail
- [x] Component tests cover each block class, each action's state, a conversation, and the gold settled state; the new component has its examples file and `UpgradeFile`'s examples cover a file with blocks
- [x] `design/system/flaiover-dashboard.md` gains a subsection, `Blocks`, under `The Upgrade page`, and `docs/users/flaiover.md` says how to settle a block

## Tasks
- T-4340 The dashboard's upgrade client and an API route run a block's actions and read its conversation
- T-4341 UpgradeBlock folds open beneath a block with its three versions, its actions, and its conversation with the merger
- T-4342 UpgradeFile places a block beneath each deep pink, red, or orange run and shows settled lines in gold
- T-4343 The dashboard design and the flaiover guide describe a block on the Upgrade page

## Notes

- `Threads.svelte` and the review page (`flaiover/src/lib/components/Review.svelte`) show how a conversation and a diff are drawn today; the block's conversation is the session's own, as S-1015's ADR keeps it, not a thread.

### Planning

- Touches, all files:
  - `UpgradeBlock.svelte`, its test, and its examples file: layout and `components.examples`.
  - `UpgradeFile.svelte`, its test, and its examples file: S-1020's component, which places the blocks.
  - `flaiover/src/routes/api/upgrade/block/+server.ts`, `flaiover/src/lib/upgrade.ts` and its test, and `flaiover/src/lib/server/repo.ts`: layout, as S-1020's routes are laid out.
  - `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`: design (criterion 6).
  - Left out: `docs/users/flai.md` and `design/system/flai-cli.md` (39% each), co-change through the Go stories; no command changes here.
- `after`: S-1020, whose page, `UpgradeFile`, and client this story extends; and S-1021, whose `upgrade.block` and conversations in `upgrade.file` it calls.
- Tasks: layer 1 T-4340 (client and route); layer 2 T-4341 (the block component); layer 3 T-4342 (blocks in the file view); layer 4 T-4343 (the documents). One task per layer: each reads the one before.
- Forecast 45m, over the 36m `flai forecast` gives for size 17. It is one component with a conversation that follows notifications, like the chat on the assistant's page, which S-0955 built in 47m. The delivery is the 23:33 `flai forecast` plays out, moved by the 9m added.
- Cost of delay 40.91 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 45m of 9h10m. Kept as given.
- 2026-12-20T08:13:14Z: moved to validating: approved by orchestrator at 2026-12-20T08:12:12Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 9d9d6c360d1372aecc00f95d22db455ab15096d9
- Lane: S-1022-20261220T081315Z
- Enqueued verified: 9d9d6c360d1372aecc00f95d22db455ab15096d9
- At: 2026-12-20T08:14:02Z

Verdict: pass. All six criteria are met; close-out passed every step at 9d9d6c3.
- 1: flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/upgrade.ts
- 2: flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/routes/api/upgrade/block/+server.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/upgrade.ts, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/template-upgrade/+page.svelte
- 3: flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/routes/template-upgrade/+page.svelte
- 4: flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeRail.svelte
- 5: flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, design/components/flaiover/src/lib/components/UpgradeRail.examples.json
- 6: design/system/flaiover-dashboard.md, docs/users/flaiover.md
