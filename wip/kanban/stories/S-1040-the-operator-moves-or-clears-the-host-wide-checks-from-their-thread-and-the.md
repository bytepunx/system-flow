---
id: S-1040
type: story
nature: improvement
title: The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:59:17Z
updated: 2026-12-23T04:25:28Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, manifest]
touches: [flai/internal/hostapi/checks_state.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, docs/operators/index.md, docs/users/flai-reference.md, design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md, design/issues/summary.md]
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
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 18
          cache_read: 115389
          cache_write: 17900
          cost: 0.0499
forecast:
  duration: 1h
  delivery: 2026-12-25T18:46:00Z
  basis: "Raised from flai forecast's 38m: two host methods, a thread action, a settings page change, docs, and an issue updated, as S-1020's page with its route took about 1h."
  by: system-flow
  at: 2026-12-23T04:12:29Z
finalized:
  by: alex
  at: 2026-12-23T04:25:28Z
---
# S-1040 The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear

## Goal

When flai serve finds host-wide checks that belong under another project root, or that should be cleared, its thread and the settings page tell the operator to run `flai serve checks move --to <root>` or `flai serve checks clear` on the host. That is part of [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md). Two host API methods run them, behind the host action S-1030 names. The thread and the settings page draw **Move the checks** and **Clear the checks**, each followed to its outcome.

## Acceptance criteria

- [ ] Host API write methods, such as `checks.move` with the target root and `checks.clear`, do what `flai serve checks move --to` and `flai serve checks clear` do (`moveHostWideChecks` and `clearHostWideChecks` in `flai/cmd/serve_checks.go`). They are registered with the host action S-1030 decides, and refused while it is off.
- [ ] The checks thread (`checksThreadText` in `flai/internal/serve/checks_thread.go`) carries the two methods as actions, with the root it proposes. The operator's words name no command.
- [ ] The settings page (`SettingsPanel.svelte`, with the text `lib/settings.ts` builds) draws **Move the checks** and **Clear the checks** with S-1032's `Actions.svelte` in place of the commands, and shows the outcome.
- [ ] Tests cover each method, refused and run; the thread's actions; and the page's buttons.
- [ ] The operators guide's I-0487 row no longer names `flai serve checks move`. `docs/users/flai-reference.md` lists the methods. I-0487 records that its checks step is done. It stays open for `flai upgrade` and `flai migrate` unless S-1030 settled them.

## Tasks
- T-4427 Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names
- T-4428 The checks thread carries Move the checks and Clear the checks in place of the commands
- T-4429 The settings page draws Move the checks and Clear the checks in place of the commands
- T-4430 The operators guide's I-0487 row drops the checks step, the flai reference lists the methods, and I-0487 records it

## Notes

One of the epic's proposed story 5.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/checks_state.go`, `checks_state_test.go` (new), `writes_methods.go`, `contract_test.go` | Criterion 1. Layout: a write spec's `build` runs `flai serve checks move` or `clear`, and `writeMethods` merges the spec lists. D-0612 for `contract_test.go`. |
| `flai/internal/serve/checks_thread.go` and its test | Criterion 2. Layout: `checksThreadText`. |
| `flaiover/src/lib/components/SettingsPanel.svelte`, `lib/settings.ts`, and their tests | Criterion 3. Layout: `lib/settings.ts` builds the command text that `SettingsPanel.svelte` shows. S-1036 changes both files too; a trial merge judges it. |
| `docs/operators/index.md`, `docs/users/flai-reference.md`, the I-0487 file, `design/issues/summary.md` | Criterion 5. |

Not taken: `docs/users/flai.md` (17%) and `design/system/flai-cli.md` (16%), weak co-change. No folder touch.

`after`:

- S-1031: this story reads its action type, for the thread's actions.
- S-1032: this story reads its `Actions.svelte` and `/api/actions` route, for the page's buttons.

Figures:

- Forecast 1h, raised from `flai forecast`'s 38m. The work is two host methods, a thread action, a settings page change, docs, and an issue updated. S-1020, a page with its route, took about 1h of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
