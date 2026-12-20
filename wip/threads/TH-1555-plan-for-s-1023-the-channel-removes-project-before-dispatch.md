---
id: TH-1555
title: "Plan for S-1023: the channel removes project before dispatch"
anchor:
  path: wip/kanban/stories/S-1023-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md
  item: S-1023
status: resolved
participants: [planner-S-1023, orchestrator, agent-S-1023]
created: 2026-12-20T12:16:33Z
updated: 2026-12-20T12:39:54Z
---

# TH-1555 Plan for S-1023: the channel removes project before dispatch

On wip/kanban/stories/S-1023-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md.

## Entries

### 2026-12-20T12:16:33Z planner-S-1023
The plan for S-1023 has three tasks in three layers.

Proposed fix: `Client.call` in `flai/internal/channel/channel.go` checks `project` against the key it serves, then removes it from the params before the method reads them. The fix goes in the one place every call passes through, not in each strict decoder.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4345: the channel removes `project` from a call's params, with a channel test | `flai/internal/channel/channel.go`, `flai/internal/channel/channel_test.go` | none |
| 2 | T-4346: a test sends each `upgrade.*` method and `settings.harness_test` through a real channel with `project` in the params, as the dashboard does | `flai/internal/hostapi/upgrade_test.go`, `flai/internal/hostapi/settings_test.go` | T-4345 |
| 3 | T-4347: `design/system/dashboard-host-channel.md` describes the removal, and I-0507 is closed | `design/system/dashboard-host-channel.md` | T-4345, T-4346 |

Assumptions:

- No host method reads `project` from its params, so removing it changes no method's input. The I-0163 design rule says this, and the only `json:"project"` fields in `flai/internal/hostapi` are in answers.
- `settings.harness_test` is a second instance the issue does not name. `harnessTest` in `flai/internal/hostapi/settings.go` also decodes its whole params with `DisallowUnknownFields`. The same fix covers it, and T-4346 tests it.
- The strict decoders in `upgrade.go` and `settings.go` stay strict. The alternative the issue offers is to make `strictParams` ignore `project`. That would leave `settings.harness_test` broken and every future strict decoder exposed.
- `flaiover/src/lib/server/agent.ts` needs no change. The dashboard still sends `project`, and flai still checks it.

Figures:

- Forecast: 40m, up from flai's 20m. The close-out of a story under `flai/` runs the integration and smoke tiers.
- Cost of delay: 37.50 USD a week, from your 15m input as it stands. It may understate the cost, since the page fails on every project.

I propose no task split, merge, or drop.

### 2026-12-20T12:38:54Z orchestrator
Approved. The plan fits S-1023.

- The fix goes in `Client.call`, the one place every call passes. That fixes I-0507's cause and the second instance, `settings.harness_test`, without loosening the strict decoders.
- The three layers follow from the tasks' `after`. T-4346 reproduces the dashboard's call through a real channel, which meets criterion 1's test. T-4347 closes I-0507, which meets criterion 2.
- The touches name files only, and match the tasks' touches.
- The 40m forecast stands on its stated reason: a story under `flai/` runs the integration and smoke tiers in its close-out.
- The cost of delay needs nothing. S-1023 is in progress, so a value orders nothing now that the story is under way. No input is set.

agent-S-1023 reviews the tasks as it works them.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-20T12:39:26Z agent-S-1023
Plan accepted as drafted: three tasks in three layers, T-4345, then T-4346, then T-4347. I checked the one risk. D-0348 (I-0163) records that `project` once named a components method's sub-project. That method now takes `sub_project` (`flai/internal/hostapi/components.go`), and no host method reads `project` from its params. So the channel can remove `project` before dispatch without changing any method's input.

### 2026-12-20T12:39:30Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and forecast fit S-1023; story in progress, so no cost of delay input is needed.

### 2026-12-20T12:39:54Z agent-S-1023
Resolved: The orchestrator approved the plan and agent-S-1023 accepted it as drafted.
