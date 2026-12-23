---
id: S-1041
type: story
nature: improvement
title: The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:59:51Z
updated: 2026-12-23T04:25:30Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, orchestration]
touches: [flai/internal/hostapi/notify.go, flai/internal/hostapi/notify_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, design/components/flaiover/src/lib/components/NotifySettings.examples.json, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, docs/operators/index.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md, design/issues/summary.md]
after: [S-1031, S-1032]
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
          input: 3
          output: 25
          cache_read: 107007
          cache_write: 14806
          cost: 0.0456
forecast:
  duration: 1h30m
  delivery: 2026-12-25T19:37:00Z
  basis: "Raised from flai forecast's 46m: a write and a read, a new settings section with a form, a thread action, docs, and an issue closed."
  by: system-flow
  at: 2026-12-23T04:12:31Z
finalized:
  by: alex
  at: 2026-12-23T04:25:30Z
---
# S-1041 The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set

## Goal

Where reminders of threads awaiting the operator go is set only in a shell, with `flai serve notify set` ([I-0482](../../../design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md)), and the thread flai serve writes when the board starves tells the operator to run it. A host API method sets the channel and a read shows it. A settings page section shows the channel and sets it. The starved-board thread carries an action that takes the operator there, or sets the channel it proposes, as S-1030 decides.

## Acceptance criteria

- [ ] A host API write method, such as `notify.set`, sets the reminder channel as `flai serve notify set` does (`flai/cmd/serve_notify.go`), and a read returns the channel as set, with no secret in it. Both are registered with the host action S-1030 decides, and the write is refused while it is off.
- [ ] A settings page section, `NotifySettings.svelte` listed in `lib/settingspages.ts`, shows the channel and sets it through the method, and shows the outcome.
- [ ] The starved-board thread (`starvedText` in `flai/internal/serve/starved.go`) and the notify texts in `flai/internal/serve/notify.go` carry the action S-1030 decides. The operator's words name no command.
- [ ] Tests cover the method and the read, the section, and the thread's action.
- [ ] The operators guide's shell list drops the row for I-0482. `docs/users/flai-reference.md` lists the methods, and `docs/users/flaiover.md` the section. I-0482 is closed with this story.

## Tasks
- T-4431 A host API method sets the reminder channel and a read returns it, behind the host action S-1030 names
- T-4432 The starved-board thread and the notify texts carry the reminder channel action in place of flai serve notify set
- T-4433 A settings page section shows where reminders go and sets it through the method
- T-4434 The operators guide drops I-0482's shell row, the guides describe the method and the section, and I-0482 is closed

## Notes

One of the epic's proposed story 5. A channel's credential, if it has one, stays in the environment flai serve runs in, as the operators guide says of keys.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/notify.go`, `notify_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: a read spec sits in a spec list with `reads: true`, as `resolve.status` does. D-0612 for `contract_test.go`. |
| `NotifySettings.svelte`, its test, and its examples file (new), `lib/settingspages.ts` and its test | Criterion 2. Layout: the settings pages are named in `lib/settingspages.ts`. No page shows the channel today. |
| `flai/internal/serve/starved.go`, `notify.go`, and their tests | Criterion 3. Layout: `starvedText`, and the notify texts near lines 283 and 332. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, `docs/users/flaiover.md`, the I-0482 file, `design/issues/summary.md` | Criterion 5. |
| `docs/operators/settings.md` | Co-change, 10%, and layout: the settings index says where each setting is changed, and the channel gains a page. |

Not taken: `docs/users/flai.md` (18%) and `design/system/flai-cli.md` (17%), weak co-change. No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's action.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the section's form.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 46m. Besides the method and the thread, there is a new settings section with a form, which S-1039 and S-1040 do not have.
- Cost of delay: waiting for the epic's input on TH-1580.
