---
id: S-1167
type: story
nature: improvement
title: Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them
status: review
owner: alex
created: 2027-01-02T08:59:27Z
updated: 2027-01-02T12:44:52Z
transitions:
  - to: ready
    at: 2027-01-02T12:08:14Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T12:26:09Z
    by: agent-S-1167
  - to: review
    at: 2027-01-02T12:44:52Z
    by: agent-S-1167
tags: [cli]
topics: [testing, guard]
touches: [flai/cmd/cmd_test.go, flai/cmd/guard_test.go, flai/cmd/guard_roles_test.go, flai/cmd/guard_decides_test.go, design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md, design/issues/summary.md]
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
  seconds: 1129
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 3
      work: 36
  subagents:
    - type: cold-reader
      runs: 1
      calls: 0
      cost: 0
      last: 2027-01-02T12:44:33Z
    - type: verifier
      runs: 1
      calls: 4
      cost: 0.2231
      last: 2027-01-02T12:41:19Z
  models:
    - model: claude-opus-5-6
      input: 82
      output: 15934
      cache_read: 11590821
      cache_write: 332412
      cost: 5.2965
    - model: claude-sonnet-5-6
      input: 12
      output: 5783
      cache_read: 139186
      cache_write: 60536
      cost: 0.2231
  strategic:
    - kind: planner
      seconds: 102
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 26
          output: 11489
          cache_read: 2184810
          cache_write: 208730
          cost: 2.3367
    - kind: orchestrator
      seconds: 115
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 10
          output: 39
          cache_read: 553944
          cache_write: 70357
          cost: 0.7845
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:27Z
  value: 25
  by: planner-S-1167
  at: 2027-01-02T12:00:31Z
forecast:
  duration: 18m
  delivery: 2027-01-02T12:43:00Z
  basis: "Its own forecast of 18m; 1st in the pull order with an in-progress limit of 2, behind S-1148 and S-1160."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:02:22Z
evidence:
  - criterion: The cause I-0633 describes no longer occurs, with a test that reproduces it where one fits
    commit: 67873b924d0652a234ef63dc4824325daaa4abc4
    files: [flai/cmd/cmd_test.go, flai/cmd/guard_roles_test.go, flai/cmd/guard_test.go, flai/cmd/guard_decides_test.go]
    test: "TestTheGuardsTestsDoNotReadTheSessionsProject, failing for all three tests before the fix; the MCP tool test and the close-out's go-test tier pass flai/cmd"
    by: agent-S-1167
    at: 2027-01-02T12:44:47Z
  - criterion: "I-0633 is closed with `flai issue close I-0633 --reason` saying what fixed it"
    commit: 67873b924d0652a234ef63dc4824325daaa4abc4
    files: [design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md, design/issues/summary.md]
    test: "the issue's status is closed with the fix under Remediation, and summary.md no longer lists it; the close-out's check passed"
    by: agent-S-1167
    at: 2027-01-02T12:44:47Z
---
# S-1167 Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Goal

This story remediates [I-0633](../../../design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md), "Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0633 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0633 is closed with `flai issue close I-0633 --reason` saying what fixed it

## Tasks
- T-5044 The tests of flai/cmd start without the session's CLAUDE_PROJECT_DIR, and a test reproduces the three failures
- T-5045 I-0633 is closed, naming the change that fixed it

## Notes

Cost of delay inputs set by flai from I-0633. time_lost_per_cycle 10m: 5m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2027-01-01T13:50:35Z, 0.8 days before this story; under one cycle counts as one).

### Planning

Solution. `TestMain` in `flai/cmd/cmd_test.go` already clears the variables in `sessionEnv`, so that no test of the package inherits the session of the agent that runs it. `CLAUDE_PROJECT_DIR` is missing from that list, although `flai guard` reads it for the assistant and the delegate (`assistantsProject` in `flai/cmd/guard.go`). Adding it there fixes the three tests I-0633 names and every later one. S-1136 cleared it in one test for I-0631, and the same fault then showed in three others, so clearing it test by test is the remedy this replaces.

Rejected: having the MCP tool `test` drop the variable from what it runs. That mends the tool alone, while `go test` or `flai test` run from a session that exports the variable would still fail.

Touches. The story declared none. No folder is kept.

- Layout, from the code I-0633 names: `flai/cmd/cmd_test.go`, which holds `sessionEnv`; `flai/cmd/guard_roles_test.go`, which takes the test that reproduces the cause; and that file, `flai/cmd/guard_test.go`, and `flai/cmd/guard_decides_test.go`, whose tests set the variable to empty, which the fix makes needless.
- The second criterion: the issue's file and `design/issues/summary.md`, which closing it changes.
- Left out of what co-change lists for these files: `flai/internal/guard/roles.go`, `flai/cmd/guard.go`, and the guides and references, since flai itself does not change. `flai/cmd/mcp_judge_test.go` holds one of the three tests and needs no edit.

It waits for no other story.

Forecast 18m, flai's figure from the six touches, unadjusted. The change is small, but the agent time is mostly the reproduction, the close-out, and the review.

Cost of delay 25.00 USD a week, the figure `flai cod` gives for the 10m a cycle flai set from the issue, unadjusted. It counts the two occurrences reported. D-0864 tells agents how to work round the fault, so later ones may go unreported.
