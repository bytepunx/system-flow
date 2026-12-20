---
id: S-1020
type: story
nature: feature
title: The dashboard's Upgrade page lists an upgrade's files in a rail with their approval status and colours each line by its provenance
status: in-progress
parent: E-0042
owner: alex
created: 2026-12-19T19:39:14Z
updated: 2026-12-20T03:58:10Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:25Z
    by: alex
  - to: in-progress
    at: 2026-12-20T03:58:10Z
    by: agent-S-1020
tags: [dashboard, template]
topics: [template, dashboard, sveltekit]
touches: [flaiover/src/routes/upgrade/+page.svelte, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/api/upgrade/file/+server.ts, flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/components/UpgradeRail.svelte, flaiover/src/lib/components/UpgradeRail.svelte.test.ts, flaiover/src/lib/components/UpgradeFile.svelte, flaiover/src/lib/components/UpgradeFile.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeRail.examples.json, design/components/flaiover/src/lib/components/UpgradeFile.examples.json, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1015, S-1019]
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
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 8
          cache_read: 94249
          cache_write: 14727
          cost: 0.0401
cost_of_delay:
  value: 54.55
  by: planner-E-0042
  at: 2026-12-19T19:48:26Z
forecast:
  duration: 1h
  delivery: 2026-12-20T05:06:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-20T03:57:54Z
finalized:
  by: alex
  at: 2026-12-19T19:53:03Z
---
# S-1020 The dashboard's Upgrade page lists an upgrade's files in a rail with their approval status and colours each line by its provenance

## Goal

The operator upgrades a project's template from the dashboard: one page says a newer template is out, starts a session, shows every file the upgrade changes in a file-explorer rail with which are approved and which are pending, colours each line of the file in view by where it came from, and lets the operator approve files one by one or all at once and finish the upgrade.

## Acceptance criteria

- [ ] An Upgrade page, in the site menu group S-1015's ADR names, says the template version the project is at and the newest, and starts a session with one button while the host action is on, naming it when it is off
- [ ] A vertical rail lists the session's files, file-explorer style, each with its status, pending or approved, and an icon for each class of line it holds
- [ ] The file in view shows each line coloured by its class with an icon beside it, as the ADR fixes them: contrast blue for unchanged template lines, green for the project's, deep pink and red for dropped lines, orange for conflicts, and gold for settled lines and blocks; each colour meets the dashboard's contrast in the light and dark themes
- [ ] Accept on a file approves it as it is on disk; Accept all approves every pending file; Finish, enabled once every file is approved, lands the upgrade on main and names its commit; Abandon ends the session after a confirmation
- [ ] The page follows the session live as the merger writes files and resolves blocks, from `flai serve`'s notifications
- [ ] Component tests cover the rail's statuses, each line class, and the buttons' states; each new component has its examples file under `design/components/`
- [ ] `design/system/flaiover-dashboard.md` gains a section, `The Upgrade page`, and `docs/users/flaiover.md` says how to upgrade a project's template from it

## Tasks
- T-4330 The dashboard's upgrade client and its API routes read and drive a session
- T-4331 UpgradeRail lists a session's files, file-explorer style, with their status and class icons
- T-4332 UpgradeFile colours each line by its class with an icon beside it
- T-4333 The Upgrade page joins the site menu, starts a session, follows it live, and accepts, finishes, or abandons it
- T-4334 The dashboard design and the flaiover guide describe the Upgrade page

## Notes

- The Docs page (`flaiover/src/routes/docs/[...path]/+page.svelte`) already pairs a file tree, `DocTree.svelte`, with a viewer, and the review page uses `DiffView.svelte`: reuse their patterns, not their components, since neither shows a status per file or a class per line.
- The block controls under deep pink, red, and orange lines are a story of their own; this page shows the blocks, coloured, without their actions.

### Planning

- Touches, all files:
  - The route, the API routes, `flaiover/src/lib/upgrade.ts` and its test, and the two components with their tests: layout of flaiover's routes and components.
  - The two examples files: `components.examples` asks one per component (`design/components/README.md`).
  - `flaiover/src/lib/sitemenu.ts` and `sitemenu.test.ts` (6%), and `flaiover/src/lib/server/repo.ts` (6%), where the server calls the host: co-change.
  - `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`: design (criterion 7).
  - Left out: `docs/users/flai.md` (37%) and `design/system/flai-cli.md` (36%), co-change through the Go stories; this story changes no command. `design/system/design-system.tokens.json`: the classes use the existing colour roles, and T-4332 widens to the token file if a colour has none. `flaiover/src/lib/server/agent.ts` (3%): S-1019 adds the methods.
- `after`: S-1015, whose ADR fixes the colours, the icons, and the menu group; and S-1019, whose host methods the routes call.
- Tasks: layer 1 T-4330 (client and routes); layer 2 T-4331 (the rail) and T-4332 (the file view), apart in files and run together; layer 3 T-4333 (the page and the menu); layer 4 T-4334 (the documents).
- Documents: `The Upgrade page` in `design/system/flaiover-dashboard.md` is this story's section; S-1022 writes `Blocks` under it.
- Forecast 1h, over the 46m `flai forecast` gives for size 23. S-0955, the assistant's page with a rail, took 47m; this page adds six line classes in two themes and live following, as S-0757's page with its live job log, which took 1h5m. The delivery is the 22:03 `flai forecast` plays out, moved by the 14m added.
- Cost of delay 54.55 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 1h of 9h10m. Kept as given.
