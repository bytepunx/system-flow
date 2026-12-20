---
id: S-1022
type: story
nature: feature
title: On the Upgrade page, a collapsible block under each deep pink, red, and orange section restores, approves, or discusses it with the merger, and a settled block turns gold
status: in-progress
parent: E-0042
owner: alex
created: 2026-12-19T19:39:44Z
updated: 2026-12-20T07:25:23Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:29Z
    by: alex
  - to: in-progress
    at: 2026-12-20T07:25:23Z
    by: agent-S-1022
tags: [dashboard, template]
topics: [template, dashboard, sveltekit]
touches: [flaiover/src/lib/components/UpgradeBlock.svelte, flaiover/src/lib/components/UpgradeBlock.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeBlock.examples.json, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, flaiover/src/routes/api/upgrade/block/+server.ts, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/server/repo.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1020, S-1021]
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
    - kind: orchestrator
      seconds: 27
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 21
          cache_read: 307486
          cache_write: 18531
          cost: 0.1203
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

- [ ] Beneath each run of deep pink, red, or orange lines in the file in view, a collapsible block shows the base, template, and project text it came from and the merger's note
- [ ] The block offers the actions its class allows, as S-1021 runs them: Restore original, Approve erasure (or Approve merge for a conflict), and Discuss, each disabled while the host action is off, naming it
- [ ] Discuss opens the block's conversation: the operator writes an entry, the merger's replies appear as they come from `flai serve`'s notifications, and the block's lines change on the page when the merger rewrites them
- [ ] A settled block folds closed and its lines show gold; a file whose blocks are all settled says so in the rail
- [ ] Component tests cover each block class, each action's state, a conversation, and the gold settled state; the new component has its examples file and `UpgradeFile`'s examples cover a file with blocks
- [ ] `design/system/flaiover-dashboard.md` gains a subsection, `Blocks`, under `The Upgrade page`, and `docs/users/flaiover.md` says how to settle a block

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
