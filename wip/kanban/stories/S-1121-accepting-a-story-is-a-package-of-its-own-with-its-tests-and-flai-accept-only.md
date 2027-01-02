---
id: S-1121
type: story
nature: improvement
title: Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:40Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli]
topics: [testing, architecture, acceptance]
touches: [flai/cmd/accept.go, flai/cmd/accept_approve_test.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_epic_test.go, flai/cmd/accept_fix_test.go, flai/cmd/accept_forge_test.go, flai/cmd/accept_formula_test.go, flai/cmd/accept_install.go, flai/cmd/accept_install_test.go, flai/cmd/accept_kluster_test.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_lock_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_merger.go, flai/cmd/accept_orchestrator_dirty_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_overlap.go, flai/cmd/accept_overlap_test.go, flai/cmd/accept_own_thread_test.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_queue_tiers_test.go, flai/cmd/accept_refusal.go, flai/cmd/accept_release_due_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_research_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_resume_test.go, flai/cmd/accept_stale_verify_test.go, flai/cmd/accept_stop.go, flai/cmd/accept_suites_test.go, flai/cmd/accept_summary_test.go, flai/cmd/accept_test.go, flai/cmd/accept_threads_test.go, flai/cmd/accept_uncommitted_test.go, flai/cmd/accept_undone_test.go, flai/cmd/accept_waiting_test.go, flai/cmd/accept_waived_test.go, flai/cmd/accept_workflow_file_test.go, flai/cmd/accept_workflow_test.go, flai/cmd/accept_worktree_test.go, flai/cmd/cmd_test.go, flai/cmd/workitems_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/cmd/accept_helpers_test.go, flai/cmd/archive.go, flai/cmd/archive_test.go, flai/cmd/branch.go, flai/cmd/branch_test.go, flai/cmd/move.go, flai/cmd/queue.go, flai/cmd/stream.go, flai/cmd/stream_diff_test.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/internal/mcpserver/queue.go, flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/internal/preview/orchestrator.go, flai/internal/preview/evidence_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, design/system/flaiover-dashboard.md, flai/cmd/accept_agreement_test.go, flai/cmd/accept_delegate_settings_test.go, flai/internal/accept/accept.go, flai/internal/accept/accept_test.go, system-flow.yaml, flai/internal/verify/select_test.go, design/system/workflow.md, design/system/devex.md, flai/internal/storygit/stopped.go, flai/internal/storygit/stopped_test.go, flai/cmd/task_done.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/landsync_test.go, design/conventions/tooling.md, design/system/strategic-agents.md, design/system/workflow-agents.md, design/system/server-performance.md]
after: [S-1118, S-1119]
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
      seconds: 747
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 95
          output: 58843
          cache_read: 11761261
          cache_write: 607183
          cost: 8.0761
    - kind: orchestrator
      seconds: 294
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 68
          output: 441
          cache_read: 2881527
          cache_write: 595666
          cost: 4.4457
    - kind: delegate
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 7
          output: 33
          cache_read: 328371
          cache_write: 76757
          cost: 0.498
cost_of_delay:
  value: 118.13
  by: system-flow
  at: 2027-01-02T09:33:02Z
forecast:
  duration: 4h30m
  delivery: 2027-01-03T17:02:00Z
  basis: "Its own forecast of 4h30m; 23rd in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119 and S-1120."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:15Z
---
# S-1121 Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints

## Goal

A story that changes how a story is accepted tests the acceptance and not all of `cmd`, and a story that changes another command no longer runs the acceptance's tests. This is the first part taken out of `cmd`, so it also shows whether moving a command's behaviour and tests out of the entry point pays.

## Acceptance criteria

- [ ] A package holds what an acceptance does: its gate, the approval for the lane, the queue's place, the merge, the commit and the archive, the send-back, and what it tells the other stories. It imports no Cobra and nothing of `cmd`.
- [ ] `flai/cmd/accept.go` and its neighbours read flags, call the package, and print. No rule of the acceptance is decided there.
- [ ] The tests of the acceptance's behaviour are in the new package and call it directly. What stays in `cmd` checks flags, words printed, exit codes, and `--json`.
- [ ] Behaviour is unchanged. Each test function that moved is listed in the narrative with where it went, and none is dropped without the test that covers the same case. The command's words, exit codes, and `--json` are the same.
- [ ] A test covers the boundary: a refusal, a send-back, and a landed story each reach the command with the exit code and the words they had.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the time of `cmd`'s short tests before and after, and the time of the new package's, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept, and the document says what that means for the next parts of `cmd`.

## Tasks
- T-4818 The logic of an acceptance moves from cmd to a package that a command calls
- T-4819 The acceptance's behaviour tests move to its package, and cmd keeps the tests of flags, words, and exit codes
- T-4820 The figures of the acceptance split and the rule for what stays in an entry point go into code-domains.md
- T-4845 What the acceptance shares with flai serve, the MCP server, and the sync moves to packages below all of them

## Notes

- `flai/internal/preview` already works out what an acceptance would do, and `flai/internal/sendback` holds the send-back. This package does what the preview describes, and uses both.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1121, whose plan the orchestrator approved on TH-1810, and again on 2027-01-02 by planner-E-0048, after S-1117. Revisited last on 2027-01-02 by planner-S-1121, which read the code again at the commit of flai 1.144.3.

- `after` S-1118: this story adds its package to `flai/domains.yaml`, and the check S-1118 writes must pass with it.
- `after` S-1119, added as TH-1826 decided: the acceptance merges pull requests through the forge pass. This story reads the package S-1119 makes, `flai/internal/serve/forgepass`, and the section in `code-domains.md` on how a split is made.
- **What S-1117 found:** this is the best of the planned splits, about 40 s a story that changes `cmd`. The acceptance's tests take 51 s, and 94 of the 120 stories that changed `cmd` changed nothing they check. The target is 41 s less for the short tests of `cmd`.
- **Where it goes:** `flai/internal/accept`, in the domain `delivery`. That domain may import neither `serve`, `hostapi`, nor the guard's. So `flai/cmd` passes in the merge on the forge, and the test helpers cannot be those of the forge split. T-4818 and T-4819 say so now.
- The layers: T-4845, then T-4818, T-4819, and T-4820.
- This is not a plain move. Almost every test runs the command, and 61 methods are declared on the command's `app`.
- Touches, all files:
  - Declared and kept: every `accept*` file of `flai/cmd`, `cmd_test.go`, and `workitems_test.go` are layout. `domains.yaml` and `code-domains.md` come from S-1117. `flai-cli.md` is design.
  - Callers, or the home of code that moves, from a scan of the names each file uses and `flai touches suggest --refs`: seven more files of `flai/cmd`, `queue.go` of `mcpserver`, and three files of `serve` with a test of theirs.
  - Where the shared pieces go: files of `messages`, `preview`, `sendback`, and `storygit`, with their tests.
  - For the tests: `accept_helpers_test.go` is a new file. `archive_test.go`, `stream_diff_test.go`, and `stream_sync_test.go` hold or run tests of the acceptance.
  - Added on 2027-01-02: `accept_agreement_test.go` and `accept_delegate_settings_test.go`, which came after the plan, and the first two files of the new package. T-4818 names the package's other files as it writes them.
  - A guard: `operator_text_test.go`, which reads `flai/cmd` by folder.
  - Added later on 2027-01-02, as the orchestrator asked on TH-1803: `system-flow.yaml` and `flai/internal/verify/select_test.go`, for T-4818. The `operator-text` tier there names neither `sendback` nor `accept`, so the guard would be skipped for the text that moves. `workflow.md` and `devex.md` list the folders of that tier, and T-4820 corrects them.
  - Design: `flaiover-dashboard.md`, 17 rows of which name the files that change.
  - Added last on 2027-01-02, by planner-S-1121:
    - Callers of the pieces T-4845 moves, from a search for their names: `task_done.go` of `flai/cmd`, and `closeoutcontinue.go` and four test files of `serve`.
    - Layout: `stopped.go` of `storygit` and its test, new files, since `sync.go` is near the limit of 2,000 lines.
    - Design: `tooling.md` is a fourth document that lists the folders of the `operator-text` tier. `strategic-agents.md`, `workflow-agents.md`, and `server-performance.md` name a function or file that moves.
    - Left out: the guides and the command reference, which head the list of `flai touches suggest`. They change when a command changes, and this story changes none.
- Forecast 4h30m, against the 3h42m `flai forecast` gives from the touches and the criteria. The 12 files added last do not change it, since each needs a few lines at most. The tests run the command 336 times, and each is read and rewritten or split.
- Cost of delay 118.13 USD a week, its share by forecast of E-0048's 900. S-1240's Notes say how the 900 are shared. `flai cod` gives 109.46, since it shares by forecast alone among 14 open stories, which include S-1120 and the splits that were dropped.
