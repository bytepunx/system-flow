---
id: S-1168
type: story
nature: improvement
title: Publishing a component with flai template push has no host API method, so the operator types it in a shell
status: backlog
owner: alex
created: 2027-01-02T08:59:28Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli, dashboard]
topics: [release, dashboard, template]
touches: [flai/internal/publish/publish.go, flai/internal/publish/publish_test.go, flai/cmd/template.go, flai/cmd/template_push_test.go, flai/internal/hostapi/publish_component.go, flai/internal/hostapi/publish_component_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/cmd/release.go, flai/cmd/release_pending_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/internal/release/component_remote.go, flai/internal/release/component_remote_test.go, flai/internal/preview/push.go, flai/internal/hostapi/reads.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/publish.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/routes/api/publish/+server.ts, flaiover/src/routes/api/publish/publish.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/template.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/contributors/template.md, docs/operators/index.md, design/issues/I-0521-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md, design/issues/summary.md]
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
    - kind: orchestrator
      seconds: 114
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 248
          cache_read: 1677002
          cache_write: 176276
          cost: 2.3327
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:28Z
  value: 10
  by: planner-S-1168
  at: 2027-01-02T12:05:28Z
forecast:
  duration: 2h15m
  delivery: 2027-01-04T16:13:00Z
  basis: "Its own forecast of 2h15m; 43rd in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165 and S-1166."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:08:07Z
---
# S-1168 Publishing a component with flai template push has no host API method, so the operator types it in a shell

## Goal

This story remediates [I-0521](../../../design/issues/I-0521-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md), "Publishing a component with flai template push has no host API method, so the operator types it in a shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0521 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0521 is closed with `flai issue close I-0521 --reason` saying what fixed it

## Tasks
- T-5046 Pushing a template version that is already on its remote answers that there is nothing to push
- T-5047 publish.component publishes one template component to its own remote under the push host action, and an action carries it
- T-5048 A publish whose template push failed carries the button that publishes that component
- T-5049 The publish preview names each released template version that its own remote lacks
- T-5050 The publish banner keeps a failed publish in view and draws the button that publishes a template its remote lacks
- T-5051 The operators guide no longer lists publishing a component as a shell step, and I-0521 is closed

## Notes

Cost of delay inputs set by flai from I-0521. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:00Z, 9.5 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1168, which read the code at the commit of flai 1.144.7.

- **When the step is needed.** A publish pushes the project, then each template component to its own remote. When only that last part fails, flai says to run `flai template push <path> --tag`.
- **The solution.** A host API write, `publish.component`, behind the `push` host action, runs that command for one template component of the project. A failed publish carries it as a button, and the publish banner draws it ([ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)). No new ADR: ADR-0402 gives the button's shape, and `push` already covers sending a release out.
- **More than the issue names, and why.** The banner draws a failed publish inside the block that lists what is ready to publish, which goes once the project's release is out. Without T-5050 the button would not be seen. T-5049 has the banner name the template for as long as its remote lacks the version, since the button is otherwise lost when the page is loaded again.
- **Layers.** T-5046, then T-5047, then T-5048 and T-5049 together, then T-5050, then T-5051.
- **`after`.** None: the story reads no other open story's output. S-1241, which moves publishing out of `flai/cmd`, changes `release.go` and `push.go` too, and a trial merge judges that.
- **Touches.** The story declared none. All are files.
  - Design: `flai-cli.md`, `flaiover-dashboard.md`, `template.md`, and the operators' and contributors' guides, which each describe the command or the gap; the issue and its summary, from the second criterion.
  - Layout: the sources of the command, the publish package, the action, the refusals, the preview, the banner, its route, and the board, each with its tests. `publish_component.go` and `component_remote.go`, with their tests, are new files.
  - Co-change with those sources: `contract_test.go`, `guardreads_test.go`, `writes_test.go`, `action_test.go`, `agent.ts`, `flai-reference.md`, `flai.md`, and `flaiover.md`.
  - Left out of what co-change lists: `docs/operators/settings.md`, since no flag or setting is added, and `flai/internal/release/release.go`, since the check of the template's remote is in a file of its own.
- **Forecast 2h15m**, against the 1h30m `flai forecast` gives from 2 criteria and 40 touches. Six done stories that each gave one shell step a host API method and a button took 1h12m to 4h03m of agent time, with a median of about 2h18m. The delivery is moved by the same difference.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence.
