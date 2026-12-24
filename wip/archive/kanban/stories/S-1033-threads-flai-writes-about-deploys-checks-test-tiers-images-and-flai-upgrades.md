---
id: S-1033
type: story
nature: improvement
title: Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:52:41Z
updated: 2026-12-24T16:26:09Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:03Z
    by: alex
  - to: in-progress
    at: 2026-12-24T06:24:40Z
    by: agent-S-1033
  - to: review
    at: 2026-12-24T07:57:09Z
    by: agent-S-1033
  - to: validate
    at: 2026-12-24T16:25:11Z
    by: flai
  - to: done
    at: 2026-12-24T16:26:09Z
    by: alex
tags: [cli]
topics: [dashboard, kluster]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md, design/issues/summary.md, flai/internal/serve/outdated_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go, flai/internal/serve/kluster_checks.go, design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md]
after: [S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5559
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 7
      work: 65
  subagents:
    - type: general-purpose
      runs: 6
      calls: 257
      cost: 15.6003
      last: 2026-12-24T07:35:49Z
  models:
    - model: claude-opus-5-5
      input: 2421
      output: 214549
      cache_read: 42372847
      cache_write: 1886961
      cost: 23.4606
  strategic:
    - kind: orchestrator
      seconds: 167
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 29
          output: 171
          cache_read: 942029
          cache_write: 139685
          cost: 0.4098
        - model: claude-sonnet-5-6
          input: 22
          output: 116
          cache_read: 1011923
          cache_write: 154390
          cost: 0.5957
forecast:
  duration: 1h45m
  delivery: 2026-12-24T10:41:00Z
  basis: "Its own forecast of 1h45m; 4th in the pull order with an in-progress limit of 2, behind S-1014, S-1058, S-0241 and S-1032."
  by: flai
  at: 2026-12-24T06:22:46Z
finalized:
  by: alex
  at: 2026-12-23T04:25:12Z
---
# S-1033 Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type

## Goal

The threads flai serve writes when a story's deploy or checks need the operator, when a scheduled test tier fails, when an agent image is missing, or when a flai upgrade must be finished by hand, each carry their steps as actions, through methods the host API already has. The operator clicks **Deploy**, **Run the checks**, **Start the cluster**, **Run the tier**, **Make the image**, or **Upgrade flai** where the text now names `flai kluster deploy`, `flai kluster up`, `flai test <tier>`, `flai image ensure`, or `flai host upgrade --version`. Each button follows its run by the status that already shows it: the deploy and checks indicators and live log of ADR-0357, Ops › Tests, the image job on Ops › Images, and the Host page.

This is the first half of section A of E-0043's inventory: the rows whose runs already have indicators. S-1032 draws these actions on the thread view without any change of its own.

## Acceptance criteria

- [x] The kluster threads (`healFor`, `deployFirst`, `heldText`, `klusterFailureText`, `teardownFailureText`, and `promoteFailureText` in `flai/internal/serve/kluster.go`) carry `kluster.deploy`, `checks.run`, or `kluster.up` for their story, as each text asks, followed by the ADR-0357 indicators.
- [x] The scheduled tier's thread (`tierThreadText` in `flai/internal/serve/tier_schedule.go`) carries `test.run` for its tier, followed on Ops › Tests.
- [x] The image threads and errors (`ImageJobError` in `flai/internal/serve/imagejob.go`, `byHand` and `containerImageJudged` in `container.go`) carry `images.ensure`, followed by the image job.
- [x] The upgrade thread (`upgradeText` in `flai/internal/serve/upgrade.go`) carries `host.upgrade` with the version, followed on the Host page.
- [x] The kluster refusals and the job wait thread that TH-1582 group 2b added (inventory rows A12 and B66–B73 in `design/system/flaiover-dashboard.md`) carry their actions: `klusterSkip`, `runIn`, `checksHostOf`, `checksAt`, and `deployOnce` in `kluster.go`, `answerRequest` in `flai/internal/serve/kluster_requests.go`, and `waitText` in `flai/internal/serve/jobwait.go` carry `settings.action` for `kluster` or `checks`, `settings.check`, `kluster.deploy`, `checks.run`, `kluster.up`, `kluster.deployments`, or `checks.status`, as each text asks. The `flai stream open` step of B71 and B73 is S-1043's.
- [x] The operator's words in each of these threads describe what happened and give no command to type. Where a story's agent acts on the thread, its words keep the command (epic outcome 5).
- [x] Tests in each file's `_test.go` find the action on the thread with the right method and parameters. The operators guide and `docs/users/flai.md` say that these threads carry buttons.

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
- 2026-12-24T16:25:11Z: moved to validate: approved by alex at 2026-12-24T16:24:50Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
