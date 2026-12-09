---
id: S-0921
type: story
nature: feature
title: When checks are running, the UI needs to reflect this
status: done
owner: alex
created: 2026-12-09T17:14:55Z
updated: 2026-12-09T19:32:56Z
transitions:
  - to: ready
    at: 2026-12-09T17:14:59Z
    by: alex
  - to: in-progress
    at: 2026-12-09T17:47:19Z
    by: agent-S-0921
  - to: review
    at: 2026-12-09T19:31:31Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T19:32:56Z
    by: orchestrator
tags: [dashboard, cli]
topics: [dashboard, kluster]
touches: [flaiover/src, design/adrs/README.md, design/adrs/0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md, flai/internal/checksstate/checksstate.go, flai/internal/checksstate/checksstate_test.go, flai/internal/serve/checks.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go, flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/serve.go, design/system/flai-cli.md, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/indicators.ts, flaiover/src/lib/indicators.test.ts, flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/AgentDot.svelte.test.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/BoardLegend.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/components/flaiover/src/lib/components/AgentDot.examples.json, design/system/flaiover-dashboard.md, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, design/components/flaiover/src/lib/components/DeploymentRow.examples.json, design/system/kluster.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, docs/users/flaiover.md, design/issues/I-0458-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6262
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 7
      work: 91
  models:
    - model: claude-opus-5-5
      input: 2801
      output: 253401
      cache_read: 43620765
      cache_write: 1400735
      cost: 22.2804
  strategic:
    - kind: planner
      seconds: 516
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 128
          output: 47302
          cache_read: 10052730
          cache_write: 258637
          cost: 0.7239
        - model: claude-opus-5-5
          input: 60
          output: 28041
          cache_read: 4993687
          cache_write: 251250
          cost: 3.5698
    - kind: orchestrator
      seconds: 176
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 59
          output: 423
          cache_read: 2204034
          cache_write: 303401
          cost: 0.8498
        - model: claude-sonnet-5-5
          input: 8
          output: 86
          cache_read: 83976
          cache_write: 39066
          cost: 0.1038
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-09T17:14:55Z
  value: 75
  by: planner-S-0921
  at: 2026-12-09T17:23:18Z
forecast:
  duration: 3h
  delivery: 2026-12-09T21:19:00Z
  basis: "Its own forecast of 3h; 1st in the pull order with an in-progress limit of 2, behind S-0910 and S-0912."
  by: flai
  at: 2026-12-09T17:39:41Z
---
# S-0921 When checks are running, the UI needs to reflect this

## Goal

Currently, it is very difficult to know when a check is running, has failed, or is completed.

The deployments and review page need to reflect the current status and when a check is running or has completed, an expandable pane showing the output stream should be visible.

The card needs to add a new icon for both deployments and check scripts to reflect to the user what is taking place.

Use a blue, pulsing dot for both deploy and check. Deploy should use a helm svg (not the branded one with the word helm, just the captain's wheel) and Check should use a checklist svg.

## Acceptance criteria
- [x] Both deploy and review pages reflect when a check is running, passed, or failed along with a collapsible pane that shows the live output of the checks
- [x] The card now adequately reflects when a deployment or check activities are occurring.

## Tasks
- T-3905 Record in an ADR how the card, the Deployments page, and the review page learn that a story's deploy or checks run is running
- T-3906 board.get's story card carries the story's running kluster job and checks run, with a test
- T-3907 flai serve tells the dashboard when a story's kluster job or checks run starts and ends, and flaiover relays it to the browser, with tests
- T-3908 The board card shows a blue pulsing helm dot while its story deploys and a blue pulsing checklist dot while its checks run, with tests
- T-3909 The Deployments page shows each story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests
- T-3910 The review page shows the story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests
- T-3911 The flaiover user guide says what the card's deploy and checks dots mean and where the live output shows

## Notes

### Planning

Plan, in layers:

| Layer | Task | What it does |
| --- | --- | --- |
| 1 | T-3905 | ADR: the card field, the notification, the two indicators, the live pane |
| 2 | T-3906 | `board.get`'s card carries the story's running deploy and checks run |
| 2 | T-3907 | flai serve notifies the dashboard when a deploy or checks run starts and ends; flaiover relays it |
| 3 | T-3908 | The card's blue pulsing helm and checklist dots |
| 3 | T-3909 | The Deployments page's states and live checks pane |
| 4 | T-3910 | The review page's states and live checks pane |
| 5 | T-3911 | The user guide |

T-3910 waits for T-3908 and T-3909 only because each writes another section of a design document it writes too (`flaiover-dashboard.md`, `kluster.md`).

Touches. The two folder touches, `flaiover/src` and `flai/cmd`, were declared on the story and are kept as declared; the tasks name the files under `flaiover/src`, which narrow it in the claim. No task changes `flai/cmd`: the host methods live under `flai/internal/hostapi`, and the plan's thread proposes dropping it. Every other touch is a file:

| Paths | Source | Why |
| --- | --- | --- |
| `flaiover/src`, `flai/cmd` | declared | the operator's |
| `design/adrs/README.md` | layout | the index the new ADR joins (T-3905) |
| `flai/internal/workitem/boardview.go` and test, `flai/internal/hostapi/board_rebase.go` and test, `flai/internal/hostapi/timing_test.go` | layout | the card field, filled as `closeout` is (T-3906) |
| `flai/internal/serve/kluster_requests.go`, `flai/internal/serve/checks.go`, and their tests | layout | where a kluster job and a checks run start and end (T-3907) |
| `flaiover/src/lib/server/agent.ts`, `flaiover/src/lib/server/events-socket.ts`, `flaiover/src/lib/events.ts`, and their tests | layout | the relay to the browser (T-3907) |
| `flaiover/src/lib/indicators.ts`, `AgentDot.svelte`, `BoardCard.svelte`, `BoardLegend.svelte.test.ts`, `flaiover/src/routes/board/+page.svelte`, and their tests | layout | the dots and the board's re-read (T-3908) |
| `flai/internal/roles/roles.go` and test, `design/workflows/roles/README.md`, `template/root/design/workflows/roles/README.md` | layout | `helm` joins the icon vocabulary the dashboard's table must equal (T-3908) |
| `flaiover/src/routes/ops/deployments/+page.svelte`, `DeploymentRow.svelte`, and their tests | design | the Deployments page (T-3909) |
| `flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/review.ts`, and their tests | design | the review page (T-3910) |
| `BoardCard`, `AgentDot`, and `DeploymentRow` examples under `design/components/flaiover/src/lib/components/` | layout | `components.examples` keeps them in step with the props |
| `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, `design/system/kluster.md`, `docs/users/flaiover.md` | design | where the notification, the indicators, and both pages are described |

`flai touches suggest` lists hub documents that co-change with `flaiover/src` and `flai/cmd` (`docs/users/flai-reference.md` 21%, `docs/users/flai.md` 13%, `docs/operators/settings.md` 9%); no command or setting changes, so none is added. The new ADR's file cannot be named yet; no folder touch is kept for it, since the ADR index is in flai's built-in shared set and `flai task done` widens the touches with it.

Forecast: `flai forecast` gave 8m (116 s per unit over 172 done feature stories, size 4 from 2 criteria and 2 touches). Raised to 3h: seven tasks across flai and flaiover and an ADR, against 1h for S-0910, a smaller change to the same review page, and close-out tiers of about 45m (flaiover 14m and integration 31m on S-0897 and S-0900). Delivery moved by the same 2h52m from flai's 17:44Z.

Cost of delay: 75.00 USD a week, as `flai cod` works it from the operator's input, 30m lost per 168h cycle at 150 USD an hour. Kept: nothing gives a reason to change it.

No `after`: the story reads nothing another open story writes. S-0910, in progress, changes `Review.svelte`, `events.ts`, and `agent.ts` too; the trial merge judges that overlap, and T-3907 and T-3910 say to sync first.

### Accepted by the orchestrator

- Verified: 2e92ea64bb4e61e8958412f29b76404872f4b664
- At: 2026-12-09T19:32:56Z

Verdict: pass — both criteria are met by the diff, and the close-out passed at the head 2e92ea64bb4e61e8958412f29b76404872f4b664.
- 1: flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/Review.svelte, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/lib/review.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/repo.ts, flai/internal/serve/jobwatch.go, flai/internal/checksstate/checksstate.go, flai/internal/hostapi/board_rebase.go
- 2: flai/internal/workitem/boardview.go, flaiover/src/lib/indicators.ts, flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/server/board.ts, flaiover/src/lib/events.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/routes/board/+page.svelte
