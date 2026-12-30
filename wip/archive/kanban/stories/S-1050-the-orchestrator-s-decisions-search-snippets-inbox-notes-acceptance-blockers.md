---
id: S-1050
type: story
nature: improvement
title: The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:52:31Z
updated: 2026-12-30T10:04:33Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:35Z
    by: alex
  - to: in-progress
    at: 2026-12-30T09:14:08Z
    by: agent-S-1050
  - to: review
    at: 2026-12-30T09:47:36Z
    by: agent-S-1050
  - to: validate
    at: 2026-12-30T10:03:39Z
    by: flai
  - to: done
    at: 2026-12-30T10:04:33Z
    by: alex
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/routes/search/+page.svelte, flaiover/src/routes/search/search.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/components/AcceptConfirm.svelte, flaiover/src/lib/components/AcceptConfirm.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/design/ProposeChange.svelte, flaiover/src/lib/components/design/ProposeChange.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2019
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 5
      work: 60
  subagents:
    - type: general-purpose
      runs: 2
      calls: 60
      cost: 1.5419
      last: 2026-12-30T09:23:02Z
    - type: verifier
      runs: 2
      calls: 12
      cost: 0.669
      last: 2026-12-30T09:46:26Z
  models:
    - model: claude-opus-5-5
      input: 268
      output: 53080
      cache_read: 21209056
      cache_write: 460979
      cost: 8.5036
    - model: claude-sonnet-5-6
      input: 28
      output: 14172
      cache_read: 696436
      cache_write: 183041
      cost: 0.669
  strategic:
    - kind: planner
      seconds: 484
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 13282
          cache_read: 2173796
          cache_write: 76515
          cost: 1.3128
        - model: claude-opus-5-6
          input: 42
          output: 18481
          cache_read: 2344296
          cache_write: 130662
          cost: 1.8839
    - kind: orchestrator
      seconds: 397
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 42
          output: 249
          cache_read: 1484461
          cache_write: 159820
          cost: 0.6186
        - model: claude-opus-5-6
          input: 46
          output: 375
          cache_read: 1913688
          cache_write: 276783
          cost: 2.7599
        - model: claude-sonnet-5-6
          input: 18
          output: 104
          cache_read: 478008
          cache_write: 88498
          cost: 0.3004
forecast:
  duration: 55m
  delivery: 2026-12-30T10:41:00Z
  basis: "Its own forecast of 55m; 2nd in the pull order with an in-progress limit of 4, behind S-1051, S-1054, S-1089, S-1090 and S-0241."
  by: flai
  at: 2026-12-30T09:01:55Z
finalized:
  by: alex
  at: 2026-12-30T06:07:36Z
evidence:
  - criterion: "flai's text is drawn through `LogText` and links its IDs: the orchestrator's last decisions in `OrchestratorPanel.svelte`, a search hit's snippet in `routes/search/+page.svelte`, the inbox notes in `InboxView.svelte`, what blocks an acceptance in `AcceptConfirm.svelte`, a block's reason in the item page's History, an unticked criterion's words on the item page, and why the limit refused a deploy on `routes/ops/deployments/+page.svelte`."
    commit: c1b5b21c5dbffcfead12a3e439afcfd678fd1dd9
    files: [flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/routes/search/+page.svelte, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/AcceptConfirm.svelte, "flaiover/src/routes/items/[id]/+page.svelte", flaiover/src/routes/ops/deployments/+page.svelte]
    test: "close-out at 33ff48c passed (vitest: OrchestratorPanel, search, Inbox, AcceptConfirm, item, deployments tests find each ID's link)"
    by: agent-S-1050
    at: 2026-12-30T09:47:27Z
  - criterion: "The dashboard's own notices link the ID they name: `planner started for E-nnnn …` in `PlannerPanel.svelte` and `PlanAction.svelte`, `… to run the role on S-nnnn …` in `RolePage.svelte`, `S-nnnn was created, but moving it … was refused` in `NewItemForm.svelte` and `design/ProposeChange.svelte`, and the checks and deploy answers `S-nnnn's checks are queued …` on `routes/ops/deployments/+page.svelte`. The check findings the two forms list link their IDs too."
    commit: c1b5b21c5dbffcfead12a3e439afcfd678fd1dd9
    files: [flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/design/ProposeChange.svelte, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
    test: "close-out at 33ff48c passed (vitest: PlannerPanel, RolePage, item notice, NewItemForm, ProposeChange findings, deployments queued/held answers link their IDs)"
    by: agent-S-1050
    at: 2026-12-30T09:47:27Z
  - criterion: A search snippet keeps its highlight of the matched words, and the hit's own link to its result still works.
    commit: 57322f64603588ff91cddc6af9cecb71a2c3ebc6
    files: [flaiover/src/routes/search/+page.svelte, flaiover/src/routes/search/search.svelte.test.ts, design/system/flaiover-dashboard.md]
    test: "search.svelte.test.ts: links the IDs a snippet names, keeps the hit's title link to its result, and leaves an ID cut at either end as text"
    by: agent-S-1050
    at: 2026-12-30T09:47:27Z
  - criterion: Each changed component's test finds a link for the ID it names.
    commit: c1b5b21c5dbffcfead12a3e439afcfd678fd1dd9
    files: [flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/routes/search/search.svelte.test.ts, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/components/AcceptConfirm.svelte.test.ts, "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/design/ProposeChange.svelte.test.ts, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts]
    test: close-out at 33ff48c passed every step, vitest tier included
    by: agent-S-1050
    at: 2026-12-30T09:47:27Z
---
# S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name

## Goal

The places of table A of E-0044's inventory that draw flai's text, or the dashboard's own notices, as plain text link every ID they name. Each draws its text through S-1049's `LogText`, or an ID it knows through S-1048's `IdLink`.

## Acceptance criteria

- [x] flai's text is drawn through `LogText` and links its IDs: the orchestrator's last decisions in `OrchestratorPanel.svelte`, a search hit's snippet in `routes/search/+page.svelte`, the inbox notes in `InboxView.svelte`, what blocks an acceptance in `AcceptConfirm.svelte`, a block's reason in the item page's History, an unticked criterion's words on the item page, and why the limit refused a deploy on `routes/ops/deployments/+page.svelte`.
- [x] The dashboard's own notices link the ID they name: `planner started for E-nnnn …` in `PlannerPanel.svelte` and `PlanAction.svelte`, `… to run the role on S-nnnn …` in `RolePage.svelte`, `S-nnnn was created, but moving it … was refused` in `NewItemForm.svelte` and `design/ProposeChange.svelte`, and the checks and deploy answers `S-nnnn's checks are queued …` on `routes/ops/deployments/+page.svelte`. The check findings the two forms list link their IDs too.
- [x] A search snippet keeps its highlight of the matched words, and the hit's own link to its result still works.
- [x] Each changed component's test finds a link for the ID it names.

## Tasks
- T-4463 flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText
- T-4464 The planner, role, new item, proposal, and deployments notices link the ID they name
- T-4696 The dashboard design says a search snippet's word at a cut end stays text

## Notes

The epic's proposed story 2, second half: S-1049 changes the shared renderers, and this story turns the rest of table A over to them.

The item page's own heading ID stays text, as table F says. Only the block reason in History and the unticked criteria's words change on that page here.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `OrchestratorPanel.svelte`, `routes/search/+page.svelte`, `InboxView.svelte`, `AcceptConfirm.svelte`, `routes/items/[id]/+page.svelte`, and their tests | Declared. Criteria 1, 3, and 4: table A's rows. `InboxView`'s test is `Inbox.svelte.test.ts`, and the item page's is `item.svelte.test.ts`. |
| `PlannerPanel.svelte`, `PlanAction.svelte`, `RolePage.svelte`, `NewItemForm.svelte`, `design/ProposeChange.svelte`, `routes/ops/deployments/+page.svelte`, and their tests | Declared. Criteria 2 and 4: table A's notice rows. |

Revisited by planner-S-1050 on 2026-12-29, against main at `ba366f8ac`. All 22 touches exist, and every text the criteria name is still plain unless noted here. What the code says about the plan:

- The search snippet has no highlight, and it sits in a `<p>` beside the hit's title link. So criterion 3 holds once the snippet is drawn with `LogText`.
- flai cuts a snippet at a fixed width (`Snippet` in `flai/internal/search/search.go`), so an ID at either edge may be cut. `S-1050` cut to `S-105…`, or `MS-0123` cut to `…S-0123`, would link to another item. T-4463 draws the word at a cut edge as plain text (approved on TH-1732).
- `AcceptConfirm.svelte` draws two more of flai's texts plain: the error that stops the preview, and why no release is cut, which names an ADR. T-4463 takes both (approved on TH-1732).
- `PlannerPanel.svelte` (`planner-said`) and `RolePage.svelte` (`<role>-said`) already draw their notices with `LogText`, so S-1049 links their IDs, and each needs only a test. S-1071, in the validating lane, changes both and keeps `LogText`.
- `PlanAction.svelte` hands its notice to the item page, which draws it with `DismissibleNotice` (`item-notice`). Its link is checked in `item.svelte.test.ts`. S-1071 keeps that path, and draws what resolves a refusal beside the button.
- S-1067, in progress, changes the item page's status line, not its History or its unticked criteria. Its block reason `awaiting the operator on TH-nnnn` gets its History link from this story.
- A kluster job's name starts with its story's ID, such as `S-0581-deploy-20261113T075900Z`. The ID in it may link too, to the same story.

Not taken from co-change: `design/system/flaiover-dashboard.md` (30%) and `docs/users/flaiover.md` (28%), since S-1048 and S-1049 describe the rule and the renderers; `routes/board/+page.svelte` (19%), whose notices go through `DismissibleNotice`, which S-1049 changes; `Review.svelte` (15%), which is S-1082's; `lib/server/repo.ts` (15%), since no data changes. The five components with an examples file keep their props, so no examples file changes. No folder touch.

Tasks and layers: T-4463, then T-4464. They share only `item.svelte.test.ts`, but both change flaiover, whose vitest and svelte-check tiers run over the whole project, so T-4464 waits for T-4463 (D-0732).

`after`: S-1049. This story reads its `LogText.svelte` and `DismissibleNotice.svelte`, which link IDs. S-1048 was dropped on 2026-12-29: every place here can be drawn with those two, and S-1049 itself waits for S-1048, so `IdLink.svelte` is on main by then all the same. `flai check` advises the drop (`wip.after-hub`).

Figures:

- Forecast 55m, `flai forecast`'s 54m rounded (124 s per unit over size 26: 4 criteria, 22 touches). The five done flaiover-only stories nearest in size, 15 to 19 touches and 5 or 6 criteria (4 for S-0202), took 10m to 58m of agent time, 46m at the median. This one has more files, and the cut IDs of the snippet to handle, so 55m stands.
- Delivery is `flai forecast`'s, which moves with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
- 2026-12-30T10:03:39Z: moved to validate: approved by alex at 2026-12-30T09:49:16Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
