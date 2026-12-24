---
id: S-1033
type: story
nature: improvement
title: Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type
status: ready
parent: E-0043
owner: alex
created: 2026-12-23T03:52:41Z
updated: 2026-12-23T20:56:38Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:03Z
    by: alex
tags: [cli]
topics: [dashboard, kluster]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go]
after: [S-1031]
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
          cache_read: 104987
          cache_write: 16976
          cost: 0.0457
forecast:
  duration: 1h45m
  delivery: 2026-12-25T11:32:00Z
  basis: "Raised from flai forecast's 44m and from the earlier 1h15m: six writers in four files, plus the eight kluster refusals and the job wait thread TH-1582 group 2b added in kluster.go, kluster_requests.go, and jobwait.go, each split between the operator's words and the agent's."
  by: planner-E-0043
  at: 2026-12-23T20:56:38Z
finalized:
  by: alex
  at: 2026-12-23T04:25:12Z
---
# S-1033 Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type

## Goal

The threads flai serve writes when a story's deploy or checks need the operator, when a scheduled test tier fails, when an agent image is missing, or when a flai upgrade must be finished by hand, each carry their steps as actions, through methods the host API already has. The operator clicks **Deploy**, **Run the checks**, **Start the cluster**, **Run the tier**, **Make the image**, or **Upgrade flai** where the text now names `flai kluster deploy`, `flai kluster up`, `flai test <tier>`, `flai image ensure`, or `flai host upgrade --version`. Each button follows its run by the status that already shows it: the deploy and checks indicators and live log of ADR-0357, Ops › Tests, the image job on Ops › Images, and the Host page.

This is the first half of section A of E-0043's inventory: the rows whose runs already have indicators. S-1032 draws these actions on the thread view without any change of its own.

## Acceptance criteria

- [ ] The kluster threads (`healFor`, `deployFirst`, `heldText`, `klusterFailureText`, `teardownFailureText`, and `promoteFailureText` in `flai/internal/serve/kluster.go`) carry `kluster.deploy`, `checks.run`, or `kluster.up` for their story, as each text asks, followed by the ADR-0357 indicators.
- [ ] The scheduled tier's thread (`tierThreadText` in `flai/internal/serve/tier_schedule.go`) carries `test.run` for its tier, followed on Ops › Tests.
- [ ] The image threads and errors (`ImageJobError` in `flai/internal/serve/imagejob.go`, `byHand` and `containerImageJudged` in `container.go`) carry `images.ensure`, followed by the image job.
- [ ] The upgrade thread (`upgradeText` in `flai/internal/serve/upgrade.go`) carries `host.upgrade` with the version, followed on the Host page.
- [ ] The kluster refusals and the job wait thread that TH-1582 group 2b added (inventory rows A12 and B66–B73 in `design/system/flaiover-dashboard.md`) carry their actions: `klusterSkip`, `runIn`, `checksHostOf`, `checksAt`, and `deployOnce` in `kluster.go`, `answerRequest` in `flai/internal/serve/kluster_requests.go`, and `waitText` in `flai/internal/serve/jobwait.go` carry `settings.action` for `kluster` or `checks`, `settings.check`, `kluster.deploy`, `checks.run`, `kluster.up`, `kluster.deployments`, or `checks.status`, as each text asks. The `flai stream open` step of B71 and B73 is S-1043's.
- [ ] The operator's words in each of these threads describe what happened and give no command to type. Where a story's agent acts on the thread, its words keep the command (epic outcome 5).
- [ ] Tests in each file's `_test.go` find the action on the thread with the right method and parameters. The operators guide and `docs/users/flai.md` say that these threads carry buttons.

## Tasks
- T-4392 Action constructors for kluster.deploy, checks.run, kluster.up, test.run, images.ensure, and host.upgrade, checked against the host API
- T-4393 The kluster threads carry Deploy, Run the checks, or Start the cluster for their story
- T-4394 The scheduled tier's thread carries Run the tier, and the upgrade thread carries Upgrade flai
- T-4395 The image threads and errors carry Make the image
- T-4396 The operators guide and the flai user guide say the deploy, checks, tier, image, and upgrade threads carry buttons
- T-4482 The kluster refusals, the kluster request answers, and the job wait thread carry Turn on, Deploy, Run the checks, or Start the cluster

## Notes

The epic's proposed story 2, flai's writers in section A, first half. S-1034 does the second half.

### Planning

Revisited by planner-E-0043 on 2026-12-23 for TH-1582 group 2b, which the operator confirmed: this story takes rows A8–A15, B66–B73, B77, and B78, and is widened to `jobwait.go` and `kluster_requests.go`. Criterion 5 and task T-4482 were added for the rows it did not cover; the other criteria are as they were.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/actions/action.go`, `action_test.go`, `flai/internal/hostapi/contract_test.go` | Criteria 1 to 5: the constructors this story's actions need, and their contract. One task writes them so that the writers do not each change `action.go`. |
| `flai/internal/serve/kluster.go` and its test | Criteria 1 and 5. Layout: the six functions criterion 1 names, `klusterPass.report` and `clear`, which write the threads, and the refusals of rows B66, B68–B71. |
| `flai/internal/serve/kluster_requests.go`, `jobwait.go`, and their tests | Declared by TH-1582 group 2b. Criterion 5: rows B67, B72, B73 (`answerRequest`) and A12 (`waitText`). |
| `flai/internal/serve/tier_schedule.go`, `upgrade.go`, and their tests | Criteria 2 and 4. Layout: `tierThreadText` and `upgradeText`. |
| `flai/internal/serve/imagejob.go`, `container.go`, and their tests | Criterion 3. Layout: `ImageJobError.Error`, `byHand`, and `containerImageJudged`. |
| `docs/operators/index.md`, `docs/users/flai.md` | Criterion 7. |
| `design/system/flai-cli.md` | Co-change, 67%: flai serve's threads are described there. |

Not taken: `docs/users/flai-reference.md` (20%), since no command or method changes, and `design/system/flaiover-dashboard.md` (16%), which S-1032 changes. No folder touch.

Tasks in four layers: T-4392; then T-4393, T-4394, T-4395; then T-4482, which waits for T-4393 because both change `kluster.go`; then T-4396.

`after`: S-1031. This story reads its action package and the thread functions (`NewByFlai`, `OpenByFlai`, `ReplyWith`) that take actions.

Figures:

- Forecast 1h45m, raised from `flai forecast`'s 44m and from the 1h15m it had before the widening. Six writers in four files, plus eight refusals and a thread in three more files, each text split between the operator's words and the agent's, with a test for each.
- Cost of delay: waiting for the epic's input on TH-1580.
