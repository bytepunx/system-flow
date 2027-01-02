---
id: S-1177
type: story
nature: improvement
title: A project the dashboard stopped serving is served again only in a shell, with flai serve project add
status: backlog
owner: alex
created: 2027-01-02T08:59:38Z
updated: 2027-01-02T12:54:46Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard]
touches: [flai/internal/serve/removed.go, flai/internal/serve/below.go, flai/internal/serve/below_test.go, flai/internal/serve/candidates.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_status_below.go, flai/cmd/serve_status_below_test.go, flai/cmd/serve_project.go, flai/cmd/serve_project_test.go, flai/cmd/serve_view.go, flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/runbooks/backup.md, design/issues/I-0552-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 235
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 27039
          cache_read: 3553288
          cache_write: 328645
          cost: 3.8807
    - kind: orchestrator
      seconds: 147
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 16
          output: 85
          cache_read: 919058
          cache_write: 142586
          cost: 1.3291
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:38Z
  value: 12.5
  by: planner-S-1177
  at: 2027-01-02T12:49:44Z
forecast:
  duration: 1h5m
  delivery: 2027-01-04T17:56:00Z
  basis: "Its own forecast of 1h5m; 50th in the pull order with an in-progress limit of 2, behind S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171, S-1172, S-1173, S-1174, S-1175 and S-1176."
  by: flai
  at: 2027-01-02T12:54:46Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:51:16Z
---
# S-1177 A project the dashboard stopped serving is served again only in a shell, with flai serve project add

## Goal

This story remediates [I-0552](../../../design/issues/I-0552-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md), "A project the dashboard stopped serving is served again only in a shell, with flai serve project add". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0552 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0552 is closed with `flai issue close I-0552 --reason` saying what fixed it

## Tasks
- T-5081 flai keeps every project the operator removed on its removed list, and lists it as not served wherever its folder is
- T-5082 Serving a removed project again registers it for the dashboard that is running, and a refused one stays on the removed list
- T-5083 The Projects settings page brings back any project you removed with Serve, and keeps the last one it can reach flai through
- T-5084 The operators guide no longer lists serving a removed project again as a gap, and I-0552 is closed

## Notes

Cost of delay inputs set by flai from I-0552. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-25T08:17:23Z, 8 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1177, from a reading of the code. No test was run.

- **What goes wrong.** The issue says that no host API method serves a project again. One does, `settings.serve`, and the Projects settings page has a **Serve** button for it. But flai remembers a removed project only when it is below an import folder, or below the folder `flai serve` was started in. Any other project leaves every list, so the page has no row to put the button on.
- **The solution.** flai remembers every project you remove, and the page lists each one with the button that is already there.
- **Two ways it would still fail.** Serving again takes the project off the list before it is registered, so a refusal would lose it, and it registers it for the configured address, not for a dashboard started on another port. T-5082 settles both.
- **The last project.** The dashboard reaches flai only through a connected project, so with the last one removed no page could bring one back. T-5083 turns Remove off there. It stays possible in a shell.
- **Not chosen.** A field on the page to type a folder in. The operator would have to remember the path, and adding an import folder already serves a project the page never listed.
- **No new ADR, method, or host action.** The list, the method, and the button are those of S-0122 and S-0123.
- **What changes beside it.** A project you removed stays listed as not served for as long as its folder is there, and adding an import folder above it does not serve it until you press Serve. That holds today for a project below a folder. `flai dashboard stop` is left as it is, and lists nothing.
- **Layers.** T-5081, then T-5082 and T-5083 together, then T-5084.
- **`after`.** None: the story reads no other open story's output. S-1119, S-1120, S-1124, and S-1126 move code in some of these files, and a trial merge judges that.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `SettingsPanel.svelte`, which the issue names, with its test, the issue, and its summary.
  - Layout: `removed.go`, `below.go`, and `candidates.go` hold the list and decide what is served. `serve_project.go`, `serve_status_below.go`, `serve_view.go`, and the two `serve.go` files remove, add, and report projects. `settings.ts` holds the page's types. The tests beside them are `below_test.go`, `serve_project_test.go`, and `serve_status_below_test.go`.
  - Design: `flai-cli.md`, `flaiover-dashboard.md`, and the guides for users and operators describe the list and the page, and `backup.md` says what the list's file holds.
  - Co-change: `flai-reference.md`, which is generated from the command's help.
  - Left out of what co-change lists: the host API's `settings.go`, its `writes_test.go`, and the dashboard's settings route with its test, since no method changes; `serve_actions.go`, `serve_settings.go`, `serve_agent.go`, `dashboard_agent.go`, `serve_actions_test.go`, and `settings.test.ts`, which hold none of this; and `docs/operators/settings.md`, since no setting is added.
- **Forecast 1h5m**, against the 54m `flai forecast` gives from 2 criteria and 23 touches. Eight done stories since S-0800, with 9 to 24 touches, that changed `flai serve` or a command together with a dashboard component took 44m to 2h of agent time, with a median of about 1h5m. The delivery is moved by the same 11 minutes.
- **Cost of delay 12.50 USD a week**, as `flai cod` gives it: 5 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, which a test found and nobody met in use.
