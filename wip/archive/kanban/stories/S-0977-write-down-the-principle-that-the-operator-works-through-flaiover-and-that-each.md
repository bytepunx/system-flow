---
id: S-0977
type: story
nature: improvement
title: Write down the principle that the operator works through flaiover, and that each need for a shell is friction to record and remove
status: done
owner: alex
created: 2026-12-16T16:01:56Z
updated: 2026-12-16T16:45:55Z
transitions:
  - to: ready
    at: 2026-12-16T16:08:06Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T16:15:19Z
    by: agent-S-0977
  - to: review
    at: 2026-12-16T16:43:57Z
    by: agent-S-0977
  - to: done
    at: 2026-12-16T16:45:55Z
    by: orchestrator
tags: [docs]
topics: [conventions, dashboard, template]
touches: [design/adrs/README.md, design/system/overview.md, design/system/flaiover-dashboard.md, design/system/continuous-improvement.md, design/conventions/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, template/CHANGELOG.md, docs/users/index.md, docs/operators/index.md, docs/contributors/index.md, design/issues/summary.md, design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md, design/issues/I-0482-the-reminder-channel-is-set-only-in-a-shell-with-flai-serve-notify.md, design/issues/I-0483-a-budget-or-login-hold-is-cleared-early-only-in-a-shell-with-flai-serve-budget.md, design/issues/I-0484-a-container-harness-s-images-network-and-login-and-the-image-job-s-switch-and.md, design/issues/I-0485-the-dashboard-s-own-image-tag-port-and-address-are-changed-only-in-a-shell-with.md, design/issues/I-0486-manifest-settings-with-no-page-are-changed-only-in-a-shell-or-by-hand-in-system.md, design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md, design/issues/I-0488-a-new-project-is-made-only-in-a-shell-with-flai-new.md, design/issues/I-0489-host-settings-with-no-page-are-changed-only-in-a-shell-with-flai-config-set-or.md, design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md, design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md, design/issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md, design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md, design/issues/I-0494-a-formula-is-run-by-hand-only-in-a-shell-with-flai-formula-run.md, design/issues/I-0495-old-images-agent-cache-folders-and-a-held-dashboard-port-are-cleared-up-only-in.md, design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1728
  priced_by: harness
  turns:
    - day: 2026-12-16
      ceremony: 1
      hand_edits: 1
      work: 34
  subagents:
    - type: explorer
      runs: 2
      calls: 117
      cost: 1.5212
      last: 2026-12-16T16:16:05Z
  models:
    - model: claude-haiku-5-5
      input: 238
      output: 114839
      cache_read: 20785745
      cache_write: 521581
      cost: 1.5212
    - model: claude-opus-5-5
      input: 2422
      output: 44151
      cache_read: 5710522
      cache_write: 486844
      cost: 5.9277
  strategic:
    - kind: planner
      seconds: 253
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 51
          output: 1610
          cache_read: 4489319
          cache_write: 236989
          cost: 1.4121
    - kind: orchestrator
      seconds: 189
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 292
          cache_read: 1403581
          cache_write: 314957
          cost: 0.6154
        - model: claude-sonnet-5-5
          input: 12
          output: 63
          cache_read: 174522
          cache_write: 48805
          cost: 0.1875
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: orchestrator
    at: 2026-12-16T16:05:09Z
  value: 50
  by: planner-S-0977
  at: 2026-12-16T16:06:31Z
forecast:
  duration: 1h15m
  delivery: 2026-12-16T19:07:00Z
  basis: flai forecast's 29m from 116 s per unit of size times size 15, raised to 1h15m for T-4138's search of the operator guide, its runbooks, and the dashboard's pages, which the size does not count.
  by: planner-S-0977
  at: 2026-12-16T16:06:31Z
finalized:
  by: orchestrator
  at: 2026-12-16T16:07:45Z
---
# S-0977 Write down the principle that the operator works through flaiover, and that each need for a shell is friction to record and remove

## Goal

Anyone who designs, plans, builds, or reviews a change here finds one stated principle to judge it by: the operator does their work through flaiover, and anything that sends them to a shell is friction to record and remove. Today no document says so. `design/system/overview.md` § Principles does not list it, and the decisions that follow it each argue it again for their own case.

## Acceptance criteria

- [x] An ADR records the principle: what the operator does through flaiover is streamlined over time, each need for direct shell access is treated as friction to be removed, and friction met in use is how the system is refined. It says what the principle does not do: it removes no consent, permission, or host action that protects the operator, and a step stays in a shell only for a reason a document gives, as `settings` does by ADR-0039.
- [x] `design/system/overview.md` § Principles states it in the list's own style and links the ADR, and `design/system/flaiover-dashboard.md` says near its opening what it means for a new feature: the operator can use it from the dashboard, or the design says why not.
- [x] `design/conventions/continuous-improvement.md` and `design/system/continuous-improvement.md` say that an operator having to use a shell for something flaiover could do, or an agent having to send them to one, is recorded as an issue like any other friction. The convention's copy in the template says the same, and `template/CHANGELOG.md` names the change.
- [x] `docs/users/index.md` and `docs/contributors/index.md` each say it in a few sentences for their own reader: what a user can expect of flaiover, and what a contributor's change is held to.
- [x] `docs/operators/index.md` has one list of what the operator still does in a shell. Each step either gives the reason it stays there, with the decision behind it, or names the open issue that records it as a gap.

## Tasks
- T-4137 Write the ADR: the operator works through flaiover, and each need for a shell is friction to record and remove
- T-4138 Find each step the operator still takes in a shell, check it against the dashboard, and file each gap as an issue
- T-4139 Write in docs/operators/index.md the one list of what the operator still does in a shell
- T-4140 State the principle in overview.md § Principles and near the opening of flaiover-dashboard.md
- T-4141 Count a trip to the shell as friction in the continuous-improvement convention, its design, and the template's copy
- T-4142 Say what the principle means for a user and for a contributor in docs/users/index.md and docs/contributors/index.md

## Notes

### The operator's words

Said on 2026-12-16, in the conversation this story came from:

> For now, we are using points of friction as opportunities to refine our system and ensure things work as intended. The goal is always to streamline what the operator can accomplish through flaiover and remove reasons the operator needs to intervene directly with shell access.

The goal is the lasting part. Using friction met in use to refine the system is how it is pursued now.

### What is there already

- [ADR-0039](../../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md) and [ADR-0259](../../../design/adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md) keep turning `settings` on as the one host action done in a shell, since it is the operator's consent to the dashboard changing the host. ADR-0259 § 7 also has flai install none of the cluster's tools.
- [ADR-0040](../../../design/adrs/0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md), [ADR-0381](../../../design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md), and [ADR-0383](../../../design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md) each name doing without a shell among their consequences.
- [ADR-0014](../../../design/adrs/0014-design-issues.md) has friction recorded with its count and cost. Nothing says that a trip to the shell counts as friction.
- `docs/operators/index.md` already has a table, for the kluster alone, of steps that stay outside the dashboard and why. It is the pattern for the last criterion.

### The example behind it

S-0975 and S-0976 came from one request in authstar. The assistant was asked to release a fix to a dependency, and twice told the operator to do it by hand. One cause was instructions a resumed conversation did not pick up, the other two permissions that did not exist.

### For the planner

- The list in `docs/operators/index.md` covers what the operator does on the host. First install, `flai serve notify set`, and the strategic agents' settings are places to look. Some are named as shell steps in one guide and have a dashboard page in another, so check each against the dashboard before it is listed.
- This story writes the principle and lists the gaps. It closes none of them: each is an issue, and the operator chooses which become stories.
- `template/root/design/system/overview.md.tmpl` describes the project made from it, not system-flow, so the principle does not go there.
- The assistant's role file is not changed here. S-0976 changes it now. The operator decided on 2026-12-16 that the assistant itself files an issue, in system-flow, when it sends them to a shell; S-0978 builds that.

Written by the assistant at the operator's request. It has no forecast, cost of delay, or tasks yet.

### Planning

Written by planner-S-0977 on 2026-12-16.

**Touches.** Every touch is a file; the story keeps no folder touch.

| Touch | From | Why |
|-------|------|-----|
| The ten paths the story declared | declared | Kept as written: each is a file a criterion names. `design/adrs/README.md` is the ADR index `flai adr new` writes. |
| `design/issues/summary.md` | layout | T-4138 files or bumps issues with `flai issue new`, which writes it. It and the issue files are in flai's built-in shared set (ADR-0334), so they hold no story. |

The new ADR's file is not named: `flai adr new` gives it its number when T-4137 runs, and S-0975 and S-0976, in progress, may take a number first. `flai task done` adds it to the touches when T-4137 commits it (ADR-0144). The issue files T-4138 writes are left unnamed for the same reason. `flai touches suggest` listed `docs/users/flai.md`, `design/system/flai-cli.md`, and `docs/users/flaiover.md` as co-changed with these paths in about a third of their commits. None is added: no criterion changes a command or a page, and the list goes in `docs/operators/index.md` alone.

**After.** None. The story reads nothing another open story writes. S-0976 changes the assistant's role file, which this story leaves alone.

**Topics.** `template` added: T-4141 changes the template's copy of the convention and its changelog.

**Forecast.** 1h15m, delivery 2026-12-16T19:07Z. `flai forecast` gave 29m: 116 s per unit of size over 231 done improvement stories, times size 15 for 5 criteria and 10 touches. Raised because the size counts files written, not T-4138's search: the operator guide alone is about 270 KB, with nine runbooks and the settings index beside it, and each shell step found is checked against the dashboard's pages before it is listed or filed. The delivery moves by the same 46 minutes from the 18:21Z `flai forecast` gave.

**Cost of delay.** 50 USD a week, as `flai cod` works it out from `penalty_per_week` 50, the input the orchestrator set on TH-1496 as recommended there. It stands: no revenue or time lost applies, since the story closes no gap itself.

**Tasks and layers.**

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4137 the ADR | nothing |
| 1 | T-4138 find the shell steps and file the gaps as issues | nothing |
| 2 | T-4140 `overview.md` and `flaiover-dashboard.md` | T-4137, for the ADR's link |
| 2 | T-4141 the continuous-improvement convention, its design, the template's copy, and the changelog | T-4137, for the ADR's link |
| 2 | T-4142 the users' and contributors' guides | T-4137, for the ADR's link |
| 2 | T-4139 the list in `docs/operators/index.md` | T-4137 for the link, T-4138 for the list's rows and issue IDs |

No two tasks of a layer share a path.

### Accepted by the orchestrator

- Verified: 815eea7aaa8770febeeb7c33452d46ae1ba2c1aa
- At: 2026-12-16T16:45:55Z

Verdict: S-0977 meets all five criteria at 815eea7aaa8770febeeb7c33452d46ae1ba2c1aa; the close-out passed there and no false statement was found. The operators list was sampled against the dashboard, not checked exhaustively.

- 1: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md, design/adrs/README.md
- 2: design/system/overview.md, design/system/flaiover-dashboard.md
- 3: design/conventions/continuous-improvement.md, design/system/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, template/CHANGELOG.md
- 4: docs/users/index.md, docs/contributors/index.md
- 5: docs/operators/index.md, design/issues/summary.md
