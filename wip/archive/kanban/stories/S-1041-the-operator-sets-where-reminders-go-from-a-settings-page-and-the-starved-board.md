---
id: S-1041
type: story
nature: improvement
title: The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:59:51Z
updated: 2026-12-25T06:48:01Z
transitions:
  - to: ready
    at: 2026-12-24T16:28:17Z
    by: alex
  - to: in-progress
    at: 2026-12-24T21:50:57Z
    by: agent-S-1041
  - to: review
    at: 2026-12-24T23:24:40Z
    by: agent-S-1041
  - to: validate
    at: 2026-12-24T23:53:11Z
    by: flai
  - to: in-progress
    at: 2026-12-24T23:53:13Z
    by: flai
  - to: review
    at: 2026-12-25T00:25:44Z
    by: agent-S-1041
  - to: validate
    at: 2026-12-25T06:26:04Z
    by: flai
  - to: done
    at: 2026-12-25T06:48:01Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, orchestration]
touches: [flai/internal/hostapi/notify.go, flai/internal/hostapi/notify_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, design/components/flaiover/src/lib/components/NotifySettings.examples.json, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, docs/operators/index.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/users/flai.md, design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md, design/issues/summary.md, flai/cmd/serve_notify.go, design/system/workflow.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, flaiover/src/lib/server/agent.ts, flaiover/src/routes/settings/settings.svelte.test.ts]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7587
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 5
      work: 111
    - day: 2026-12-25
      ceremony: 2
      work: 36
  subagents:
    - type: general-purpose
      runs: 4
      calls: 153
      cost: 7.5313
      last: 2026-12-24T22:46:20Z
  models:
    - model: claude-opus-5-5
      input: 2381
      output: 158991
      cache_read: 40169558
      cache_write: 1457650
      cost: 20.0967
  strategic:
    - kind: planner
      seconds: 238
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 66
          output: 22229
          cache_read: 3384683
          cache_write: 124011
          cost: 2.1139
    - kind: orchestrator
      seconds: 60
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 198
          cache_read: 971513
          cache_write: 131310
          cost: 0.4138
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h45m
  delivery: 2026-12-25T00:33:00Z
  basis: "Its own forecast of 1h45m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1035, S-1039, S-1040, S-0241 and S-1036."
  by: flai
  at: 2026-12-24T21:24:01Z
finalized:
  by: alex
  at: 2026-12-23T04:25:30Z
---
# S-1041 The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set

## Goal

Where reminders of threads awaiting the operator go is set only in a shell, with `flai serve notify set` ([I-0482](../../../design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md)), and the thread flai serve writes when the board starves tells the operator to run it. A host API method sets the channel and a read shows it. A settings page section shows the channel and sets it. The starved-board thread carries an action that takes the operator there, or sets the channel it proposes, as S-1030 decides.

## Acceptance criteria

- [x] A host API write method, such as `notify.set`, sets the reminder channel as `flai serve notify set` does (`flai/cmd/serve_notify.go`), and a read returns the channel as set, with no secret in it. Both are registered with the host action S-1030 decides, and the write is refused while it is off.
- [x] A settings page section, `NotifySettings.svelte` listed in `lib/settingspages.ts`, shows the channel and sets it through the method, and shows the outcome.
- [x] The starved-board thread (`starvedText` in `flai/internal/serve/starved.go`) and the notify texts in `flai/internal/serve/notify.go` carry the action S-1030 decides. The operator's words name no command.
- [x] Tests cover the method and the read, the section, and the thread's action.
- [x] The operators guide's shell list drops the row for I-0482. `docs/users/flai-reference.md` lists the methods, and `docs/users/flaiover.md` the section. I-0482 is closed with this story.

## Tasks
- T-4431 A host API method sets the reminder channel and a read returns it, behind the host action S-1030 names
- T-4432 The starved-board thread and the notify texts carry the reminder channel action in place of flai serve notify set
- T-4433 A settings page section shows where reminders go and sets it through the method
- T-4434 The operators guide drops I-0482's shell row, the guides describe the method and the section, and I-0482 is closed

## Notes

One of the epic's proposed story 5. A channel's credential, if it has one, stays in the environment flai serve runs in, as the operators guide says of keys.

### Planning

Revisited by planner-S-1041. The four tasks and their layers stand.

Touches, where each came from:

| Touch | Task | Source |
|-------|------|--------|
| `flai/internal/hostapi/notify.go`, `notify_test.go` (new), `writes_methods.go`, `contract_test.go` | T-4431 | Declared. Criterion 1. D-0612 for `contract_test.go`. |
| `flai/internal/hostapi/settings.go`, `settings_test.go` | T-4431 | Layout: every write of the host configuration is a `settings.*` spec with `hostwide: true` under the `settings` action, such as `settings.check` and `settings.dashboard_hosts`. |
| `flai/internal/hostapi/writes_test.go`, `guardreads_test.go` | T-4431 | Layout: both list every write method, as S-1040's plan found. |
| `flai/cmd/serve_view.go`, `serve_view_test.go` | T-4431 | Layout: `hostSettings` builds the `host` block `settings.get` serves, where the read can ride with no new read method. |
| `flai/internal/serve/starved.go`, `notify.go`, and their tests | T-4432 | Declared. Criterion 3. |
| `flai/internal/serve/remind.go`, `budget.go`, and their tests | T-4432 | Layout: each warns "set one in a shell on the host with flai serve notify set", the same words criterion 3 removes. |
| `NotifySettings.svelte`, its test, and its examples file (new), `lib/settingspages.ts` and its test | T-4433 | Declared. Criterion 2. |
| `flaiover/src/lib/components/SettingsPanel.svelte` and its test | T-4433 | Layout: `SettingsPanel.svelte` draws each section named in `SETTINGS_SECTIONS`, so a new section is drawn there. |
| `flaiover/src/lib/settings.ts` and its test | T-4433 | Layout: `SETTINGS_KINDS` and `SettingsView` type what `/api/settings` posts and reads. |
| `docs/operators/index.md`, `docs/operators/settings.md`, `docs/users/flai-reference.md`, `docs/users/flaiover.md`, the I-0482 file, `design/issues/summary.md` | T-4434 | Declared. Criterion 5. |
| `flai/cmd/serve_notify.go` | T-4434 | Layout: `scripts/flai-reference.sh` generates `flai-reference.md` and the flag index in `settings.md` from the command help. |
| `docs/users/flai.md` | T-4434 | Co-change, 19%, and design: its host settings table (line 228) names only the command for `notify.url` and `notify.command`. |
| `design/system/workflow.md` | T-4434 | Design: line 545 says the starved thread names `flai serve notify set`. |
| `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md` | T-4434 | Co-change, 17% and 12%, and design: they list the host API's settings methods and the settings sections. |

No folder touch.

`after`:

- S-1031: this story reads its action type in `flai/internal/actions`, for the starved thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the section's button and outcome, as S-1040 does (TH-1586).

Figures:

- Forecast 1h45m, raised from `flai forecast`'s 1h25m on 38 touches. A new settings section with its own form and examples file, a read that must leave out a secret, two sub-projects, and a regenerated reference weigh more than their touch count. The epic planner's 1h30m was set on 19 touches.
- Cost of delay: no value. `flai cod` refuses it: neither S-1041 nor E-0043 has inputs. The input is asked on the epic in TH-1580, which awaits the operator, so it is not asked again here.
- 2026-12-24T23:53:11Z: moved to validate: approved by alex at 2026-12-24T23:52:03Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-24T23:53:13Z: moved to in-progress: state job S-1041-20261224T235312Z on entering validate: the rebase stopped on conflicts in flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/settings.test.ts: the rebase of story/S-1041 onto main stopped on conflicts in flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/settings.test.ts, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1041.state.log
- 2026-12-25T06:26:04Z: moved to validate: approved by alex at 2026-12-25T06:06:35Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
