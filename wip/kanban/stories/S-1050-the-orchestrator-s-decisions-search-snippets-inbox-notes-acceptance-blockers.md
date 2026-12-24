---
id: S-1050
type: story
nature: improvement
title: The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:52:31Z
updated: 2026-12-24T06:16:25Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/routes/search/+page.svelte, flaiover/src/routes/search/search.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/components/AcceptConfirm.svelte, flaiover/src/lib/components/AcceptConfirm.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/PlanAction.svelte, flaiover/src/lib/components/PlanAction.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/design/ProposeChange.svelte, flaiover/src/lib/components/design/ProposeChange.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts]
after: [S-1048, S-1049]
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
      seconds: 238
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 13282
          cache_read: 2173796
          cache_write: 76515
          cost: 1.3128
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 42
          output: 249
          cache_read: 1484461
          cache_write: 159820
          cost: 0.6186
draft: true
forecast:
  duration: 50m
  delivery: 2026-12-25T17:01:00Z
  basis: "Its own forecast of 50m; 33rd in the pull order with an in-progress limit of 2, behind S-1014, S-1059, S-1058, S-0241, S-1032, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1039, S-1040, S-1041, S-1042, S-1043, S-1044, S-1045, S-1046, S-1047, S-1048 and S-1049."
  by: flai
  at: 2026-12-24T06:16:25Z
---
# S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name

## Goal

The places of table A of E-0044's inventory that draw flai's text, or the dashboard's own notices, as plain text link every ID they name. Each draws its text through S-1049's `LogText`, or an ID it knows through S-1048's `IdLink`.

## Acceptance criteria

- [ ] flai's text is drawn through `LogText` and links its IDs: the orchestrator's last decisions in `OrchestratorPanel.svelte`, a search hit's snippet in `routes/search/+page.svelte`, the inbox notes in `InboxView.svelte`, what blocks an acceptance in `AcceptConfirm.svelte`, and a block's reason in the item page's History.
- [ ] The dashboard's own notices link the ID they name: `planner started for E-nnnn …` in `PlannerPanel.svelte` and `PlanAction.svelte`, `… to run the role on S-nnnn …` in `RolePage.svelte`, `S-nnnn was created, but moving it … was refused` in `NewItemForm.svelte` and `design/ProposeChange.svelte`, and the checks and deploy answers `S-nnnn's checks are queued …` on `routes/ops/deployments/+page.svelte`.
- [ ] A search snippet keeps its highlight of the matched words, and the hit's own link to its result still works.
- [ ] Each changed component's test finds a link for the ID it names.

## Tasks
- T-4463 flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText
- T-4464 The planner, role, new item, proposal, and deployments notices link the ID they name

## Notes

The epic's proposed story 2, second half: S-1049 changes the shared renderers, and this story turns the rest of table A over to them.

The item page's own heading ID stays text, as table F says. Only the block reason in History changes on that page here.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `OrchestratorPanel.svelte`, `routes/search/+page.svelte`, `InboxView.svelte`, `AcceptConfirm.svelte`, `routes/items/[id]/+page.svelte`, and their tests | Declared. Criteria 1, 3, and 4: table A's rows. `InboxView`'s test is `Inbox.svelte.test.ts`, and the item page's is `item.svelte.test.ts`. |
| `PlannerPanel.svelte`, `PlanAction.svelte`, `RolePage.svelte`, `NewItemForm.svelte`, `design/ProposeChange.svelte`, `routes/ops/deployments/+page.svelte`, and their tests | Declared. Criteria 2 and 4: table A's notice rows. |

Revisited by planner-S-1050 on 2026-12-23: every declared touch exists on main, and `flai touches suggest` adds nothing this story changes. What the layout shows:

- The search snippet has no highlight today. flai's `search.query` sends it as plain text, and `routes/search/+page.svelte` draws `{h.snippet}` in a `<p>` beside the hit's title link, not inside it. So criterion 3 holds once the snippet is drawn with `LogText`: there is no highlight to lose, and no link sits inside the hit's link. The split of highlighted runs in T-4463's Work is not needed; this is proposed on the plan thread.
- `PlannerPanel.svelte` (`planner-said`) and `RolePage.svelte` (`<role>-said`) already draw their notices with `LogText`, so S-1049's T-4460 links their IDs; each needs only a test.
- `PlanAction.svelte` hands its notice to the item page through `onresult`, and the item page draws it with `DismissibleNotice` (`item-notice`), which S-1049's T-4460 changes. Its link is seen in `item.svelte.test.ts`, so T-4464 also touches that test.
- `NewItemForm.svelte` and `design/ProposeChange.svelte` draw their `error` as `<p>{error}</p>`, which needs `LogText`.

Not taken from co-change: `design/system/flaiover-dashboard.md` (31%) and `docs/users/flaiover.md` (30%), since S-1048 and S-1049 describe the rule and the renderers; `routes/board/+page.svelte` (19%), whose `planner started for …` notice goes through `DismissibleNotice`, which S-1049 changes; `lib/server/repo.ts` (16%) and `lib/server/search.ts`, since the snippet's text does not change. No folder touch.

Tasks and layers: T-4463, then T-4464. They share only `item.svelte.test.ts`, but both change flaiover, whose vitest and svelte-check tiers run over the whole project, so T-4464 waits for T-4463 (D-0732).

`after`: S-1048 and S-1049. This story reads S-1048's `IdLink.svelte` for the notices it builds, and S-1049's `LogText.svelte` and `DismissibleNotice.svelte`, which link IDs, for flai's text and the item page's notice.

Figures:

- Forecast 50m, `flai forecast`'s 52m rounded (118 s per unit over size 26: 4 criteria, 22 touches). Three of the eleven components need only a test, which balances the item page's test serving two tasks. Delivery is `flai forecast`'s, 2026-12-26T00:58Z, from the story's place in the pull order (32nd, in-progress limit 2).
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
