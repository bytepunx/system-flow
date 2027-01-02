---
id: S-1170
type: story
nature: improvement
title: A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it
status: backlog
owner: alex
created: 2027-01-02T08:59:30Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, git]
touches: [flai/internal/storygit/gitstate.go, flai/internal/storygit/gitstate_test.go, flai/internal/hostapi/main_init.go, flai/internal/hostapi/main_init_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/refused_thread_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/checkout.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0523-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md, design/issues/I-0488-a-new-project-is-made-only-in-a-shell-with-flai-new.md, design/issues/summary.md]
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
      seconds: 461
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 98
          output: 37289
          cache_read: 4284873
          cache_write: 146420
          cost: 0.2513
        - model: claude-opus-5-6
          input: 34
          output: 31109
          cache_read: 4299761
          cache_write: 338931
          cost: 4.1937
    - kind: orchestrator
      seconds: 74
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 12
          output: 106
          cache_read: 501842
          cache_write: 99125
          cost: 0.7555
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:30Z
  value: 10
  by: planner-S-1170
  at: 2027-01-02T12:14:13Z
forecast:
  duration: 1h45m
  delivery: 2027-01-04T16:33:00Z
  basis: "Its own forecast of 1h45m; 44th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168 and S-1169."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:15:46Z
---
# S-1170 A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it

## Goal

This story remediates [I-0523](../../../design/issues/I-0523-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md), "A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0523 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0523 is closed with `flai issue close I-0523 --reason` saying what fixed it

## Tasks
- T-5055 main.init makes the project's folder a git repository, or writes a missing .git/config again, and an action carries it
- T-5056 main.status says when the main checkout has no git or no .git/config, and serves the button for it
- T-5057 The container harness's refusal of a checkout with no git or no .git/config carries the button that puts it right, and names no command
- T-5058 Ops › Main checkout draws a project with no git, a missing .git/config, and a repository with no commit, each with what puts it right
- T-5059 The operators guide no longer lists git init for a container harness as a shell step, and I-0523 is closed

## Notes

Cost of delay inputs set by flai from I-0523. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:05Z, 9.5 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1170, which read the code of flai 1.144.7.

- **When the step is needed.** A strategic agent, such as the planner, that runs on the container harness mounts the project's `.git/config` read-only. flai refuses the start when that file is missing or docker has made a folder of it, and when the project has no `.git` at all. The refusal for the config says to run `git init`.
- **The solution.** A host API write, `main.init`, makes the folder a git repository or writes the missing config again, and commits nothing. The refusal carries it as a button, and the page Ops › Main checkout draws it for as long as it is needed ([ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)).
- **No new ADR.** `main.init` is one more method of the kind [ADR-0429](../../../design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md) decides. It changes only the main checkout, so it takes no host action, and it loses no commit, branch, or stash.
- **Why flai does not do it unasked.** A lost config took the remote and its settings with it, which the operator has to know, and [ADR-0281](../../../design/adrs/0281-a-strategic-agent-s-container-mounts-the-main-checkout-s-git-config-read-only.md) has flai refuse such a start.
- **Left out.** The first commit of a new repository stays in a shell, as after `flai new`. T-5059 records it on I-0488, which S-1203 remediates.
- **Not checked.** The plan could not run git, so what `git init` does to a repository whose config is missing or a folder is assumed, not tested. T-5055 checks it with real git first.
- **Layers.** T-5055, then T-5056, then T-5057 and T-5058 together, then T-5059.
- **`after`.** None: the story reads no other open story's output. S-1150 changes the same page, and S-1149 records more on a failed run. A trial merge judges both.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `container.go` with its tests, the issue, and its summary.
  - Design: `flai-cli.md`, `flaiover-dashboard.md`, and `strategic-agents.md`, which describe the refusal, the page, and the gap. The guides in `docs/users` and `docs/operators` do the same for users and operators.
  - Layout: `gitstate.go` and `main_init.go`, with their tests, are new. `main_status.go`, `action.go`, `checkout.ts`, and `MainCheckout.svelte` hold what is extended, with their tests and the component's examples.
  - Convention: `contract_test.go`, `guardreads_test.go`, and `agent.ts`, which `code-quality.md` names for a new host API method.
  - T-5059 adds the file of I-0488.
  - Left out of what co-change lists: `flai-reference.md` and `settings.md`, since no command or setting is added; `workflow.md` and `project-manifest.md`, which do not describe this; and `writes_test.go`, since a new method's calls are covered in its own test file.
- **Forecast 1h45m**, against the 1h4m `flai forecast` gives from 2 criteria and 28 touches. Six done stories that each gave one shell step a host API method and a button (S-1039, S-1040, S-1041, S-1043, S-1045, S-1046) took 1h12m to 4h03m of agent time, with a median of about 2h18m. This one is smaller than most of them, since the page, the actions, and the other methods for the main checkout are there. The delivery is moved by the same difference.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, which was found in an inventory and not met in use.
