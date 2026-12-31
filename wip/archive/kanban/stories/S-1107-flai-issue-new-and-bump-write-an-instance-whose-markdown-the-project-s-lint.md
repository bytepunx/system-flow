---
id: S-1107
type: story
nature: remediation
title: flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it
status: done
owner: alex
created: 2026-12-30T15:05:03Z
updated: 2026-12-31T08:09:53Z
transitions:
  - to: ready
    at: 2026-12-31T04:42:34Z
    by: alex
  - to: in-progress
    at: 2026-12-31T07:19:55Z
    by: agent-S-1107
  - to: review
    at: 2026-12-31T08:00:14Z
    by: agent-S-1107
  - to: validate
    at: 2026-12-31T08:01:34Z
    by: flai
  - to: done
    at: 2026-12-31T08:09:53Z
    by: alex
tags: [cli, issues]
topics: [testing, docs, issues, adr]
touches: [design/adrs/README.md, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/issues_test.go, flai/internal/issues/record_test.go, flai/internal/issues/fold_test.go, flai/internal/issues/impact_test.go, flai/internal/issues/merge_test.go, flai/internal/issues/same_second_test.go, flai/internal/issues/stories_test.go, flai/internal/issues/usage_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/cmd/check.go, flai/cmd/check_test.go, flai/cmd/accept_summary_test.go, flai/cmd/stream_sync_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/serve/serve_test.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/flai-cli.md, design/system/continuous-improvement.md, design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md, design/issues/I-0613-flai-issue-new-bump-and-close-write-a-title-note-or-reason-into-design-issues.md, design/issues/summary.md, design/adrs/0425-flai-issue-new-bump-and-close-refuse-an-issue-whose-markdown-the-project-s-lint.md, flai/internal/issues/lint_test.go, flai/cmd/stream.go, flai/cmd/verify_test.go, design/system/strategic-agents.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 2433
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 15
      work: 23
  subagents:
    - type: verifier
      runs: 2
      calls: 19
      cost: 1.3188
      last: 2026-12-31T07:53:43Z
  models:
    - model: claude-opus-5-6
      input: 1817
      output: 57050
      cache_read: 6466605
      cache_write: 487934
      cost: 6.3451
    - model: claude-sonnet-5-6
      input: 44
      output: 27321
      cache_read: 2286126
      cache_write: 326751
      cost: 1.3188
  strategic:
    - kind: planner
      seconds: 238
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 22273
          cache_read: 3068834
          cache_write: 282071
          cost: 3.3159
    - kind: orchestrator
      seconds: 482
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 29
          output: 143
          cache_read: 1706495
          cache_write: 158907
          cost: 2.3755
        - model: claude-sonnet-5-6
          input: 22
          output: 101
          cache_read: 840296
          cache_write: 129615
          cost: 0.5117
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:05:03Z
  value: 62.5
  by: planner-S-1107
  at: 2026-12-30T15:25:39Z
forecast:
  duration: 1h15m
  delivery: 2026-12-31T09:38:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 1, behind S-1110."
  by: flai
  at: 2026-12-31T07:13:49Z
finalized:
  by: orchestrator
  at: 2026-12-30T15:31:07Z
evidence:
  - criterion: The cause I-0605 describes no longer occurs, with a test that reproduces it where one fits
    commit: ffb083edb8b18e46e07439b6b91f51c70fcc5b7f
    files: [flai/internal/issues/issues.go, flai/internal/issues/lint_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/cmd/check.go, flai/internal/mcpserver/issues_test.go]
    test: "TestTextTheLintRejectsIsRefusedAndNothingIsWritten writes I-0603's pattern through New, Bump, and Close; TestIssueCommandsRefuseTextTheLintRejects covers the commands"
    by: agent-S-1107
    at: 2026-12-31T08:00:06Z
  - criterion: "I-0605 is closed with `flai issue close I-0605 --reason` saying what fixed it"
    commit: ffb083edb8b18e46e07439b6b91f51c70fcc5b7f
    files: [design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md, design/issues/summary.md]
    test: I-0605 is closed with a reason naming S-1107 and ADR-0425, and flai check passed in the close-out
    by: agent-S-1107
    at: 2026-12-31T08:00:06Z
---
# S-1107 flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Goal

This story remediates [I-0605](../../../design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md), "flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0605 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0605 is closed with `flai issue close I-0605 --reason` saying what fixed it

## Tasks
- T-4771 flai/internal/issues refuses a new, bumped, or closed issue whose markdown the project's lint rejects, writing nothing
- T-4772 flai issue answers a lint refusal with exit 4 and each finding, and a close-out records any finding's words without being refused
- T-4773 The design and the user guide say what flai issue refuses, and I-0605 and I-0613 are closed with what fixed them

## Notes

Cost of delay inputs set by flai from I-0605. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:04:49Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed solution, to be confirmed on TH-1788 before T-4771 is built: `flai issue new`, `bump`, and `close` pass the issue they would write through `workitem.Repo.LintGuard`, as the writers of work items, threads, and digest entries do, and refuse text the lint rejects, writing nothing.

The tasks also cover [I-0613](../../../design/issues/I-0613-flai-issue-new-bump-and-close-write-a-title-note-or-reason-into-design-issues.md), recorded after this story was made, which has the same cause and adds `close`, bare URLs, and email addresses.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/issues/issues.go`, `record.go` | Layout: every issue file is written there |
| `flai/internal/issues/issues_test.go`, `record_test.go` | Co-change and layout: the reproducing tests |
| `fold_test.go`, `impact_test.go`, `merge_test.go`, `same_second_test.go`, `stories_test.go`, `usage_test.go`, all in `flai/internal/issues` | References: they call `Bump` or `Close`, whose arguments change |
| `flai/cmd/accept_summary_test.go`, `flai/cmd/stream_sync_test.go`, `flai/internal/mergequeue/batch_test.go`, `flai/internal/serve/serve_test.go` | References: they call `Bump` |
| `flai/cmd/issue.go`, `flai/internal/mcpserver/issues.go`, and their tests | Co-change and references: the commands and the MCP tools |
| `flai/cmd/check.go`, `flai/cmd/check_test.go` | References: a close-out records findings through `RecordOnce` |
| `docs/users/flai-reference.md`, `docs/users/flai.md`, `design/system/flai-cli.md`, `design/system/continuous-improvement.md` | Co-change and design: they describe the commands |
| `design/adrs/README.md` | Layout: the ADR index, written with the new ADR, whose file no task can name yet |
| The I-0605 and I-0613 files, `design/issues/summary.md` | Criterion 2 and T-4773: closing an issue writes both |

No touch is a folder. `docs/operators/settings.md`, which co-change lists, is left out because no flag or setting changes. `flai/internal/hostapi` is left out because it already maps exit 4 of the issue commands to a refusal.

- **Forecast, 1h15m:** lowered from flai's 2h17m, which counts 28 touches. Ten of them are tests where only a call's arguments change. S-0836, S-0275, S-0911, and S-0978, on the lint or the issue commands, took 48m, 1h8m, 1h14m, and 1h26m of agent time. The delivery moves by the same 1h2m.
- **Cost of delay, 62.50 USD a week:** flai's figure, unchanged: 25m a cycle at 150 USD an hour, one cycle a week. I-0613's 10m is not in the inputs, which are the operator's.
- 2026-12-31T08:01:34Z: moved to validate: approved by alex at 2026-12-31T08:00:26Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
