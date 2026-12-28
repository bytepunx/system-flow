---
id: S-1040
type: story
nature: improvement
title: The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:59:17Z
updated: 2026-12-24T22:49:03Z
transitions:
  - to: ready
    at: 2026-12-24T16:28:15Z
    by: alex
  - to: in-progress
    at: 2026-12-24T21:22:52Z
    by: agent-S-1040
  - to: review
    at: 2026-12-24T22:34:51Z
    by: agent-S-1040
  - to: validate
    at: 2026-12-24T22:48:36Z
    by: flai
  - to: done
    at: 2026-12-24T22:49:03Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, manifest]
touches: [flai/internal/hostapi/checks_state.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, design/system/flai-cli.md, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/cmd/serve_checks.go, docs/operators/index.md, docs/users/flai-reference.md, design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts]
after: [S-1031, S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4330
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 4
      hand_edits: 1
      work: 109
  subagents:
    - type: general-purpose
      runs: 3
      calls: 97
      cost: 4.0701
      last: 2026-12-24T21:51:45Z
  models:
    - model: claude-opus-5-5
      input: 5385
      output: 103876
      cache_read: 30197131
      cache_write: 1007770
      cost: 14.6931
  strategic:
    - kind: planner
      seconds: 90
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 3465
          cache_read: 702316
          cache_write: 55847
          cost: 0.4725
    - kind: orchestrator
      seconds: 87
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 27
          output: 205
          cache_read: 842224
          cache_write: 127601
          cost: 0.3638
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h15m
  delivery: 2026-12-24T22:51:00Z
  basis: "Its own forecast of 1h15m; 4th in the pull order with an in-progress limit of 4, behind S-1014, S-0241, S-1036 and S-1039."
  by: flai
  at: 2026-12-24T21:10:20Z
finalized:
  by: alex
  at: 2026-12-23T04:25:28Z
---
# S-1040 The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear

## Goal

When flai serve finds host-wide checks that belong under another project root, or that should be cleared, its thread and the settings page tell the operator to run `flai serve checks move --to <root>` or `flai serve checks clear` on the host. That is part of [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md). Two host API methods run them, behind the host action S-1030 names. The thread and the settings page draw **Move the checks** and **Clear the checks**, each followed to its outcome.

## Acceptance criteria

- [x] Host API write methods, such as `checks.move` with the target root and `checks.clear`, do what `flai serve checks move --to` and `flai serve checks clear` do (`moveHostWideChecks` and `clearHostWideChecks` in `flai/cmd/serve_checks.go`). They are registered with the host action S-1030 decides, and refused while it is off.
- [x] The checks thread (`checksThreadText` in `flai/internal/serve/checks_thread.go`) carries the two methods as actions, with the root it proposes. The operator's words name no command.
- [x] The settings page (`SettingsPanel.svelte`, with the text `lib/settings.ts` builds) draws **Move the checks** and **Clear the checks** with S-1032's `Actions.svelte` in place of the commands, and shows the outcome.
- [x] Tests cover each method, refused and run; the thread's actions; and the page's buttons.
- [x] The operators guide's I-0487 row no longer names `flai serve checks move`. `docs/users/flai-reference.md` lists the methods. I-0487 records that its checks step is done. It stays open for `flai upgrade` and `flai migrate` unless S-1030 settled them.

## Tasks
- T-4427 Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names
- T-4428 The checks thread carries Move the checks and Clear the checks in place of the commands
- T-4429 The settings page draws Move the checks and Clear the checks in place of the commands
- T-4430 The operators guide's I-0487 row drops the checks step, the flai reference lists the methods, and I-0487 records it

## Notes

One of the epic's proposed story 5.

### Planning

Revisited by planner-S-1040 on 2026-12-23. Touches, where each came from:

| Touch | Source | Task |
|-------|--------|------|
| `flai/internal/hostapi/checks_state.go`, `checks_state_test.go` (new), `writes_methods.go` | Declared. Criterion 1; layout: `writeMethods` merges each spec list. | T-4427 |
| `flai/internal/hostapi/contract_test.go` | Declared. D-0612. | T-4427 |
| `flai/internal/hostapi/writes_test.go`, `guardreads_test.go` | Layout, added: `writes_test.go` tables every write method's params and argv, refused and run, and `guardreads_test.go` lists every write method; `settings.checks_timeout` is in both. | T-4427 |
| `design/system/flai-cli.md` | Design, added: its `flai hostapi` row names the settings write methods, `settings.check` and `settings.checks_timeout` among them. | T-4427 |
| `flai/internal/serve/checks_thread.go` and its test | Declared. Criterion 2; layout: `checksThreadText`. | T-4428 |
| `flaiover/src/lib/components/SettingsPanel.svelte`, `lib/settings.ts`, and their tests | Declared. Criterion 3; layout: `CHECKS_MOVE` and `CHECKS_CLEAR` in `lib/settings.ts`, drawn in the panel's `checks-hostwide` notice. S-1036 changes both files too; a trial merge judges it. | T-4429 |
| `design/system/flaiover-dashboard.md` | Design and co-change (5%), added: its `/settings/:page` row says the notice names `flai serve checks move --to <root>` and `flai serve checks clear`. | T-4429 |
| `docs/users/flaiover.md` | Co-change (5%), added: its checks section names the two commands. | T-4429 |
| `flai/cmd/serve_checks.go` | Layout, added: `docs/users/flai-reference.md` is generated from the command help (`scripts/flai-reference.sh`), so the reference lists the methods only when a command's help names them. | T-4430 |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0487 file, `design/issues/summary.md` | Declared. Criterion 5. | T-4430 |

Not taken:

- `docs/users/flai.md` (17%), `docs/operators/settings.md` (11%), `design/system/project-manifest.md`, `flai/cmd/serve_settings.go`, `flai/cmd/check.go`, and `flai/internal/config/config.go`: they name `flai serve checks move` and `clear --host-wide` as what removes a key in a shell, and those commands stay.
- No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's actions. S-1030's decision on the host action, which this story reads too, comes with it, since S-1031 waits for S-1030.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the page's buttons.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 50m (size 25: 5 criteria, 20 touches; it was 38m on the 14 touches declared before). The work spans two sub-projects: two host methods with their test tables, a thread action, a settings page change, the design, the user docs, a regenerated reference, and an issue updated. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: no value yet. `flai cod` refuses it: neither S-1040 nor E-0043 has inputs. The operator's input on the epic is asked on TH-1580; the value follows from it by this story's forecast share.
- 2026-12-24T22:48:36Z: moved to validate: approved by alex at 2026-12-24T22:48:32Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
