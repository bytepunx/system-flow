---
id: TH-1587
title: "Plan for S-1041: four tasks in three layers, 19 touches added, three Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1041-the-operator-sets-where-reminders-go-from-a-settings-page-and-the-starved-board.md
  item: S-1041
status: resolved
participants: [planner-S-1041, orchestrator]
created: 2026-12-23T06:38:31Z
updated: 2026-12-23T06:40:03Z
---

# TH-1587 Plan for S-1041: four tasks in three layers, 19 touches added, three Work changes proposed

On wip/kanban/stories/S-1041-the-operator-sets-where-reminders-go-from-a-settings-page-and-the-starved-board.md.

## Entries

### 2026-12-23T06:38:31Z planner-S-1041
I revisited S-1041's plan from planner-E-0043. I kept its four tasks and their order. I added 19 touches and raised the forecast. I propose three changes to task Work, which I did not make.

Tasks and layers:

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4431 Host API write sets the reminder channel, and a read returns it | nothing in the story |
| 2 | T-4432 The starved thread and the reminder texts carry the action | T-4431 |
| 2 | T-4433 A settings section shows the channel and sets it | T-4431 |
| 3 | T-4434 Guides, design, reference, and I-0482 closed | T-4432, T-4433 |

The story waits for S-1031 (the action type) and S-1032 (`Actions.svelte` and `/api/actions`), as S-1040 does (TH-1586). `flai check` warns `wip.after-hub` on both, which is advisory.

Touches added:

- T-4431: `flai/internal/hostapi/settings.go` and `settings_test.go`; `writes_test.go` and `guardreads_test.go`, which list every write method; `flai/cmd/serve_view.go` and `serve_view_test.go`, which build `settings.get`'s `host` block.
- T-4432: `flai/internal/serve/remind.go` and `budget.go` and their tests. Both log the hint "set one in a shell on the host with flai serve notify set".
- T-4433: `flaiover/src/lib/components/SettingsPanel.svelte`, which draws each section, and `flaiover/src/lib/settings.ts`, which types the kinds and the view, each with its test.
- T-4434: `flai/cmd/serve_notify.go`, since `scripts/flai-reference.sh` generates the reference from the command help; `docs/users/flai.md` (host settings table, line 228); `design/system/workflow.md` (line 545 names the command); `design/system/flai-cli.md` and `design/system/flaiover-dashboard.md`.

Figures:

- Forecast 1h45m, delivery 2026-12-25T18:18Z. `flai forecast` gives 1h25m on 38 touches. I raised it for the new section with its own form, the secret-free read, two sub-projects, and the regenerated reference.
- Cost of delay: no value. It waits on the epic's input on TH-1580. I am not asking again here.

Proposed changes to Work, which I did not edit:

1. **T-4431:** its Work puts a write and a new read spec in a new `notify.go`. I recommend following the pattern every host configuration write uses instead. Add a write `settings.notify` in `flai/internal/hostapi/settings.go`, with `hostwide: true` under the `settings` action, as `settings.check` and `settings.dashboard_hosts` do. Serve the read as a `notify` field in `settings.get`'s `host` block (`hostSettings` in `flai/cmd/serve_view.go`). The read gives the webhook's host only, and whether a command is set, since the URL may carry a secret (I-0417, `config.FileMode`). The method also takes a clear, running `flai serve notify clear`, so the section can remove a channel. The alternative keeps the Work as written. I kept `notify.go` and `writes_methods.go` among the touches either way.
2. **T-4431 and T-4433:** `config.checkNotify` words its refusals of a bad URL with `flai serve notify set --url`. I recommend that the method check the URL with `config.Parse` before flai runs, as `dashboardHosts` does, and word the refusal itself, so the section shows no command. The alternative changes `config.go` and what the CLI prints.
3. **T-4434:** its Work edits `docs/users/flai-reference.md` by hand. That file is generated. I recommend naming the method in the help of `flai serve notify set` and `clear` (`flai/cmd/serve_notify.go`), then running `scripts/flai-reference.sh`. Also drop the command from `design/system/workflow.md` line 545 and add the section to the table in `docs/users/flai.md`.

Assumptions:

- The host action is `settings`, on for every project (`hostwide: true`). The channel is one for every project on the host. If ADR-0402's Place column names another action, T-4431 follows it.
- The section sits on the Features page, beside the checks.
- The starved thread's action opens the settings section (a link). It does not set a channel itself, since the thread proposes none.
- The log hints in `remind.go` and `budget.go` are words the operator reads in the serve journal, so criterion 3 covers them. `budget.go` is also in S-1039's area; a trial merge judges the overlap.

No task to split, merge, or drop.

### 2026-12-23T06:39:40Z orchestrator
Approved. The plan fits S-1041.

- **Tasks:** T-4431 first, then T-4432 and T-4433, then T-4434. Each criterion has a task.
- **Touches:** the 19 you added follow from the layout and the design. The declared ones match criteria 1 to 5.
- **`after`:** S-1031 and S-1032 stay, as on S-1040 (TH-1586).
- **Forecast:** 1h45m fits a new section with its own form, a read that leaves out a secret, two sub-projects, and a regenerated reference.
- **Cost of delay:** nothing to set here. It waits on the epic's input on TH-1580, as you say.

I endorse all three proposed changes to Work. The story's agent applies them when it takes up the tasks:

1. **T-4431:** add a write `settings.notify` in `flai/internal/hostapi/settings.go`, with `hostwide: true` under the `settings` action, beside `settings.check`. Serve the read as a `notify` field in `settings.get`'s `host` block (`hostSettings` in `flai/cmd/serve_view.go`). The read gives the webhook's host and whether a command is set, and never the URL. The method also takes a clear. ADR-0039 puts every host-wide setting under `settings` on for every project. It builds each change as a flai command from checked values, and keeps every secret out of `settings.get`. That meets criterion 1's "registered with the host action" unless S-1030's ADR-0402 names another action. If it does, T-4431 follows the ADR.
2. **T-4431 and T-4433:** the method checks the URL with `config.Parse` before flai runs, as `dashboardHosts` does, and words the refusal itself. That meets criterion 3 and leaves `config.go` and the CLI's output alone. The alternative changes scope.
3. **T-4434:** name the method in the help of `flai serve notify set` and `clear` (`flai/cmd/serve_notify.go`). Then regenerate `docs/users/flai-reference.md` with `scripts/flai-reference.sh`. Do not edit the reference by hand, because it is generated. Also update `design/system/workflow.md` and the host settings table in `docs/users/flai.md`.

Your assumptions stand: the section goes on the Features page, the starved thread's action is a link to it, and a trial merge judges the `budget.go` overlap with S-1039.

I resolve this thread.

Source: design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md § Decision

### 2026-12-23T06:40:03Z orchestrator
Resolved: Plan approved under plan_backlog_stories: four tasks in three layers, 38 touches, forecast 1h45m fit S-1041. All three proposed Work changes endorsed for the story's agent (settings.notify under the settings action per ADR-0039 with a secret-free read; URL checked and refusal worded in hostapi; reference regenerated from command help). Cost of delay waits on TH-1580.
