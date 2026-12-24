---
id: S-1032
type: story
nature: feature
title: The dashboard draws a message's actions as buttons that run their step and follow it to its outcome, on threads, the review page, and the inbox
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:51:18Z
updated: 2026-12-24T16:24:34Z
transitions:
  - to: ready
    at: 2026-12-23T04:25:10Z
    by: alex
  - to: in-progress
    at: 2026-12-24T06:24:41Z
    by: agent-S-1032
  - to: review
    at: 2026-12-24T07:16:46Z
    by: system-flow
  - to: validate
    at: 2026-12-24T16:23:57Z
    by: flai
  - to: done
    at: 2026-12-24T16:24:34Z
    by: alex
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/routes/api/actions/+server.ts, flaiover/src/routes/api/actions/actions.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/Actions.svelte.test.ts, design/components/flaiover/src/lib/components/ActionButton.examples.json, design/components/flaiover/src/lib/components/Actions.examples.json, flaiover/src/lib/server/repo.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/server/inbox.ts, flaiover/src/lib/server/inbox.test.ts, design/components/flaiover/src/lib/components/InboxView.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/EditorDialog.svelte.test.ts]
after: [S-1030, S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3136
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 3
      work: 60
  subagents:
    - type: explorer
      runs: 1
      calls: 12
      cost: 0.186
      last: 2026-12-24T06:25:40Z
    - type: general-purpose
      runs: 6
      calls: 290
      cost: 16.7705
      last: 2026-12-24T07:08:44Z
  models:
    - model: claude-haiku-5-5
      input: 26
      output: 15648
      cache_read: 1328076
      cache_write: 156308
      cost: 0.186
    - model: claude-opus-5-5
      input: 2477
      output: 273193
      cache_read: 47544182
      cache_write: 1335898
      cost: 23.0081
  strategic:
    - kind: orchestrator
      seconds: 172
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 19
          output: 128
          cache_read: 668987
          cache_write: 81622
          cost: 0.2841
        - model: claude-sonnet-5-6
          input: 40
          output: 151
          cache_read: 2223751
          cache_write: 173450
          cost: 1.4085
forecast:
  duration: 2h30m
  delivery: 2026-12-24T10:10:00Z
  basis: "Its own forecast of 2h30m; 3rd in the pull order with an in-progress limit of 2, behind S-1014, S-1058 and S-0241."
  by: flai
  at: 2026-12-24T06:22:46Z
finalized:
  by: alex
  at: 2026-12-23T04:25:07Z
---
# S-1032 The dashboard draws a message's actions as buttons that run their step and follow it to its outcome, on threads, the review page, and the inbox

## Goal

Where a thread entry carries actions, the operator clicks a button instead of opening a shell. Each button runs its action's host API method, turns into its running state with a link to where the run shows, and then shows the outcome, following the status S-1030's ADR names for it. While the host action a button needs is off, the dashboard says which one and offers **Turn on** while `settings` is on.

The buttons come from two components every later story of E-0043 uses: one that draws an action and follows it, and one that draws a list of them with the host action gate. The first place they appear is where S-1031's actions are: the thread view, the review page, and the inbox. The rebase send-back's **Rebase and resolve** is the first button the operator sees.

## Acceptance criteria

- [x] A route under `routes/api/actions` runs an action: it checks that the method is one the host API offers and that the host action it needs is on, then asks for it through `Repo.write`. It answers a refusal with the refusal's own data. It also serves the run record of S-1031 for an action that has no status of its own.
- [x] `lib/actions.ts` follows each action by the status S-1030's ADR names: `resolve.status`, the `kluster` and `checks` events of ADR-0357, the image job, the agent dots, the upgrade watch, the merge queue, the validating lane, or the run record. It follows through the WebSocket's `listen`/`follow` where an event exists, and polls otherwise. Tests cover each kind.
- [x] `ActionButton.svelte` draws one action: its label; after the click, its running state with a link to the page where the run shows; then its outcome, passed or failed with the reason. A second click while it runs starts nothing. Component tests cover each state.
- [x] `Actions.svelte` draws a list of actions. It draws a button only while the host action its method needs is on. Otherwise it says which host action is off, with a **Turn on** button through `settings.action` while `settings` is on, and the operators guide's reason while it is not. Nothing ADR-0385 § 5 keeps in a shell gets a **Turn on** button.
- [x] The thread view (`Threads.svelte`), the review page (`Review.svelte`), and the inbox (`InboxView.svelte`) draw each entry's actions with `Actions.svelte`. A story sent back for a rebase shows **Rebase and resolve** on its thread, its review page, and its inbox entry. The button follows the job through `resolve.status` to its end.
- [x] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` describe the buttons, how each run is followed, and the host action gate.

## Tasks
- T-4386 A route under routes/api/actions runs an action's method after checking it is offered and its host action is on, and serves the run record
- T-4387 lib/actions.ts follows each action by the status the ADR names, through the WebSocket where an event exists and by polling otherwise
- T-4388 ActionButton draws one action through its running state to its outcome, and Actions draws a list behind the host action gate with Turn on
- T-4389 The thread view draws each entry's actions
- T-4390 The review page and the inbox draw a send-back's actions, and Rebase and resolve follows the job to its end there
- T-4391 The dashboard design and the dashboard user guide describe the action buttons, how each run is followed, and the host action gate

## Notes

The epic's proposed story 2, the dashboard's half. The components are the base that S-1036, S-1037, S-1038, and the new-method stories S-1039 to S-1046 draw their buttons with.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/routes/api/actions/+server.ts`, `actions.test.ts` (new), `flaiover/src/lib/server/agent.ts`, `agent.test.ts` | Criterion 1. D-0612: a new host method the dashboard needs goes in `REQUIRED_METHODS`. Layout: `Repo.write` in `lib/server/repo.ts`, `respond()` in `lib/server/respond.ts`. |
| `flaiover/src/lib/actions.ts`, `actions.test.ts` (new) | Criterion 2. Layout: `listen` and `follow` in `lib/events.ts`, the resolve polling in `Review.svelte`, and `lib/hostflai.svelte.ts`. |
| `ActionButton.svelte`, `Actions.svelte`, their tests and examples files (new) | Criteria 3 and 4. Design: `design/components/README.md` gives every component an examples file. |
| `flaiover/src/lib/server/repo.ts`, `Threads.svelte`, its test and examples | Criterion 5. Layout: `ThreadEntry` in `repo.ts` and the local `Entry` type in `Threads.svelte`. |
| `Review.svelte` and its test, `InboxView.svelte`, `Inbox.svelte.test.ts`, `lib/server/inbox.ts` and its test, `InboxView.examples.json` | Criterion 5. |
| `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | Criterion 6. |

Not taken: `design/system/flai-cli.md` (29%) and `docs/users/flai.md` (28%), flai's side, which S-1031 changes. No folder touch.

`after`:

- S-1030: this story reads its ADR's rule for the host action gate and the status that follows each method.
- S-1031: this story reads the actions `threads.list` returns and the run record's read method it adds.

Figures:

- Forecast 2h30m, raised from `flai forecast`'s 54m. The work is two components, a route, eight followers, and three pages. S-1028, one dashboard page with its route, took 1h20m of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T16:23:57Z: moved to validate: approved by alex at 2026-12-24T16:23:23Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
