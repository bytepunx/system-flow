---
id: S-1033
type: story
nature: improvement
title: Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:52:41Z
updated: 2026-12-23T04:25:12Z
transitions: []
tags: [cli]
topics: [dashboard, kluster]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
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
  duration: 1h15m
  delivery: 2026-12-25T11:32:00Z
  basis: "Raised from flai forecast's 42m: six writers in four files, each text split between the operator's words and the agent's, after S-1031 supplies the type."
  by: system-flow
  at: 2026-12-23T04:12:20Z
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
- [ ] The operator's words in each of these threads describe what happened and give no command to type. Where a story's agent acts on the thread, its words keep the command (epic outcome 5).
- [ ] Tests in each file's `_test.go` find the action on the thread with the right method and parameters. The operators guide and `docs/users/flai.md` say that these threads carry buttons.

## Tasks
- T-4392 Action constructors for kluster.deploy, checks.run, kluster.up, test.run, images.ensure, and host.upgrade, checked against the host API
- T-4393 The kluster threads carry Deploy, Run the checks, or Start the cluster for their story
- T-4394 The scheduled tier's thread carries Run the tier, and the upgrade thread carries Upgrade flai
- T-4395 The image threads and errors carry Make the image
- T-4396 The operators guide and the flai user guide say the deploy, checks, tier, image, and upgrade threads carry buttons

## Notes

The epic's proposed story 2, flai's writers in section A, first half. S-1034 does the second half.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/actions/action.go`, `action_test.go`, `flai/internal/hostapi/contract_test.go` | Criteria 1 to 4: the constructors this story's actions need, and their contract. One task writes them so that the writers do not each change `action.go`. |
| `flai/internal/serve/kluster.go` and its test | Criterion 1. Layout: the six functions it names, and `klusterPass.report` and `clear`, which write the threads. |
| `flai/internal/serve/tier_schedule.go`, `upgrade.go`, and their tests | Criteria 2 and 4. Layout: `tierThreadText` and `upgradeText`. |
| `flai/internal/serve/imagejob.go`, `container.go`, and their tests | Criterion 3. Layout: `ImageJobError.Error`, `byHand`, and `containerImageJudged`. |
| `docs/operators/index.md`, `docs/users/flai.md` | Criterion 6. |
| `design/system/flai-cli.md` | Co-change, 67%: flai serve's threads are described there. |

Not taken: `docs/users/flai-reference.md` (23%), since no command or method changes, and `design/system/flaiover-dashboard.md` (17%), which S-1032 changes. No folder touch.

`after`: S-1031. This story reads its action package and the thread functions (`NewByFlai`, `OpenByFlai`, `ReplyWith`) that take actions.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 42m. The work is mechanical once S-1031 has landed, but there are six writers in four files. Each text is split between the operator's words and the agent's, with a test for each.
- Cost of delay: waiting for the epic's input on TH-1580.
