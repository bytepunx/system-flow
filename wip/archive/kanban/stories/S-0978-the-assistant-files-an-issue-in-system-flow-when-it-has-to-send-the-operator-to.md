---
id: S-0978
type: story
nature: feature
title: The assistant files an issue in system-flow when it has to send the operator to a shell, from whichever project it is working in
status: done
owner: alex
created: 2026-12-16T16:07:57Z
updated: 2026-12-17T03:27:17Z
transitions:
  - to: ready
    at: 2026-12-16T21:28:47Z
    by: alex
  - to: in-progress
    at: 2026-12-16T21:28:52Z
    by: agent-S-0978
  - to: review
    at: 2026-12-17T03:24:43Z
    by: agent-S-0978
  - to: done
    at: 2026-12-17T03:27:17Z
    by: alex
blocked:
  - from: 2026-12-16T22:40:25Z
    until: 2026-12-17T03:10:32Z
    reason: awaiting the operator on TH-1500
tags: [cli]
topics: [assistant, conventions]
touches: [flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/continuous-improvement.md, docs/users/flai.md, template/CHANGELOG.md, flai/internal/serve/upstream.go, flai/internal/serve/upstream_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/record_test.go, docs/users/flai-reference.md, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/roles/baseline_test.go, design/system/flai-cli.md, docs/operators/settings.md, flai/cmd/project.go, flai/internal/issues/stories.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/guard/elsewhere.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md, design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md]
after: [S-0976, S-0977]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5149
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 5
      work: 50
    - day: 2026-12-17
      work: 13
  models:
    - model: claude-opus-5-5
      input: 22645
      output: 86324
      cache_read: 13715800
      cache_write: 844124
      cost: 11.3083
  strategic:
    - kind: planner
      seconds: 566
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 94
          output: 37083
          cache_read: 6065924
          cache_write: 206410
          cost: 0.4395
        - model: claude-opus-5-5
          input: 60
          output: 29671
          cache_read: 5724279
          cache_write: 239399
          cost: 3.6537
    - kind: orchestrator
      seconds: 211
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 59
          output: 520
          cache_read: 2521331
          cache_write: 413343
          cost: 1.0522
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: orchestrator
    at: 2026-12-16T16:10:08Z
  value: 50
  by: planner-S-0978
  at: 2026-12-16T16:16:31Z
forecast:
  duration: 1h15m
  delivery: 2026-12-16T19:16:00Z
  basis: "Its own forecast of 1h15m; 2nd in the pull order with an in-progress limit of 2, behind S-0241."
  by: flai
  at: 2026-12-16T17:51:02Z
finalized:
  by: alex
  at: 2026-12-16T21:28:36Z
---
# S-0978 The assistant files an issue in system-flow when it has to send the operator to a shell, from whichever project it is working in

## Goal

When the operator's assistant cannot do what it was asked because flai or flaiover has no way to, and so sends the operator to a shell, it files that gap as an issue in the system-flow project itself, where it can be fixed. It does so in every project it works in. Today it files nothing, and an issue it did file would stay in the project it was asked in, where nobody who works on flai looks.

## Acceptance criteria

- [x] When the assistant, asked in any project on the host, has to tell the operator to do by hand something flai or flaiover could do, it files an issue in the system-flow project in the same turn, and its answer names the issue by its ID and project.
- [x] When system-flow already has an open issue for the same gap, that issue is bumped with the new occurrence and no second one is opened.
- [x] The issue says what the operator asked for, what the assistant could not do and why, what the operator had to do instead, and which project it came from. It holds no secret, no customer data, and nothing copied from the other project's files.
- [x] The assistant files nothing for a permission that is only off, for a step a document keeps in a shell for a reason, or for a gap that is the other project's own to fix.
- [x] Where the host has no system-flow project to file in, the assistant's answer says that the gap was not recorded and gives the text of the issue. It files it in no other project instead.
- [x] Filing in system-flow opens no other write to the assistant in a project that is not its own: `flai guard` still refuses it the rest, and a test shows it.
- [x] The three copies of the assistant's role file carry the instruction and stay equal, an ADR refining ADR-0380 records the decision, and `design/system/strategic-agents.md`, `design/system/continuous-improvement.md`, and `docs/users/flai.md` describe it.

## Tasks
- T-4143 File, bump, and list issues in the host's system-flow project with flai issue --upstream
- T-4144 Let flai guard pass the assistant's flai issue --upstream and refuse its other flai writes aimed at another project's checkout
- T-4145 Tell the assistant in its three role files to file in system-flow each time it sends the operator to a shell
- T-4146 Record in an ADR refining ADR-0380 how the assistant files in system-flow, and describe it in the design and the user guide

## Notes

### Decided by the operator

On 2026-12-16, in the conversation this story came from, the operator was asked whether the assistant should file an issue itself whenever it has to send them to a shell. They answered:

> So long as the assistant files the issue with system flow, then yes

This story reads "with system flow" as the system-flow project, not the project the assistant was asked in.

### The example behind it

In authstar the assistant twice told the operator to release a fix to haberdasher by hand. Nothing recorded it until the operator raised it here, where it became S-0975 and S-0976.

### For the planner

- How the assistant reaches system-flow from another project is not chosen. Its MCP server is the project's own, and `flai issue new` writes in the checkout it runs in. I-0453 and I-0454 are issues first recorded in authstar and filed here afterwards, since the fault was flai's.
- How flai knows which project on the host is system-flow is not chosen either. `flai serve` knows every project it serves, and a project's manifest names its template's repository.
- The issue is written in system-flow's main checkout from outside any story, so whether it is committed there at once needs an answer. ADR-0352 has a story's start commit issue files left uncommitted.
- The touches are the documents and the role file alone. The code's are for the plan to add.
- `after` S-0976, which is changing the same role file, and S-0977, whose ADR says what counts as friction.

Written by the assistant at the operator's request. It has no forecast, cost of delay, or tasks yet.

### Planning

Four tasks in three layers: T-4143; then T-4144 and T-4145; then T-4146. The plan thread is TH-1499. The plan rests on three choices put to the operator there: the assistant files through `flai issue new`, `bump`, and `list` with `--upstream`; flai finds system-flow as the served project whose manifest `repo` names `github.com/bytepunx/system-flow`; and the issue stays uncommitted in system-flow's main checkout until its next acceptance or story start (ADR-0248, ADR-0352).

Touches, and where each came from. Every touch is a file, and no folder touch is kept.

- The 8 touches the story declared are kept: declared. They are the three role files, the ADR index, the three documents the criteria name, and the template's changelog.
- `flai/cmd/issue.go`, `flai/cmd/issue_test.go`, `flai/internal/issues/issues.go`, `issues_test.go`, `record.go`, and `record_test.go`: layout. The issue commands take their project from the working directory today, and `record.go` holds `FindOpenByTitle`, which the bump of criterion 2 uses. T-4143 names them.
- `flai/internal/serve/upstream.go` and `upstream_test.go`: layout. These are new files beside `serve.go`, whose `Dir.Projects()` lists the projects `flai serve` serves. T-4143 names them.
- `docs/users/flai-reference.md`: layout. It is generated from the commands' flags, and a test fails while it lags.
- `flai/internal/guard/assist.go`, `assist_test.go`, `roles.go`, and `roles_test.go`: layout. These hold the role `assist`'s rules and its tests, which criterion 6 needs. T-4144 names them.
- `flai/internal/roles/baseline_test.go`: layout. It compares the baseline role file with the template's copy alone, so criterion 7 needs the project's copy added. T-4145 names it.
- `design/system/flai-cli.md`: co-change. `flai touches suggest` ranked it first, at 46% of the commits that changed the declared touches, and it describes the issue commands.
- `flai touches suggest` ranked other files too. None is predicted. `docs/operators/index.md` and `docs/operators/settings.md` fall out because no setting is added. `design/system/workflow.md` and the dashboard's documents fall out because nothing changes there. The conventions fall out because the step lives in the role file.

Figures:

- Forecast 1h15m. `flai forecast` gave 59m: 117 s per unit of size over 182 done feature stories on claude-opus-5-5, times size 30 (7 criteria, 23 touches), second in the pull order. I raised it because S-0974 spent 1h03m in progress for one guard rule and one permission. This story adds a flag that finds another project on the host, as well as a guard rule, the role step, an ADR, and four documents. The delivery is flai's, replanned from the 1h15m and the pull order.
- Cost of delay 50 USD a week, as `flai cod` gives it from the operator's `penalty_per_week` of 50 (TH-1498). The story has no epic and no other input.

`after`:

- S-0977: S-0978 reads its ADR, which says what counts as friction. T-4145's step and T-4146's ADR cite it for criterion 4.
- S-0976: kept as the story declared it. S-0978 reads no output of S-0976. The two stories change the same role file and two of the same documents, which ADR-0230 leaves to a trial merge. TH-1499 proposes dropping it.
