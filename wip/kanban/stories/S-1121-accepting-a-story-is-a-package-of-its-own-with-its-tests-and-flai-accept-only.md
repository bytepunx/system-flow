---
id: S-1121
type: story
nature: improvement
title: Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:40Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, acceptance]
touches: [flai/cmd/accept.go, flai/cmd/accept_approve_test.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_epic_test.go, flai/cmd/accept_fix_test.go, flai/cmd/accept_forge_test.go, flai/cmd/accept_formula_test.go, flai/cmd/accept_install.go, flai/cmd/accept_install_test.go, flai/cmd/accept_kluster_test.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_lock_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_merger.go, flai/cmd/accept_orchestrator_dirty_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_overlap.go, flai/cmd/accept_overlap_test.go, flai/cmd/accept_own_thread_test.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_queue_tiers_test.go, flai/cmd/accept_refusal.go, flai/cmd/accept_release_due_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_research_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_resume_test.go, flai/cmd/accept_stale_verify_test.go, flai/cmd/accept_stop.go, flai/cmd/accept_suites_test.go, flai/cmd/accept_summary_test.go, flai/cmd/accept_test.go, flai/cmd/accept_threads_test.go, flai/cmd/accept_uncommitted_test.go, flai/cmd/accept_undone_test.go, flai/cmd/accept_waiting_test.go, flai/cmd/accept_waived_test.go, flai/cmd/accept_workflow_file_test.go, flai/cmd/accept_workflow_test.go, flai/cmd/accept_worktree_test.go, flai/cmd/cmd_test.go, flai/cmd/workitems_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/cmd/accept_helpers_test.go, flai/cmd/archive.go, flai/cmd/archive_test.go, flai/cmd/branch.go, flai/cmd/branch_test.go, flai/cmd/move.go, flai/cmd/queue.go, flai/cmd/stream.go, flai/cmd/stream_diff_test.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/internal/mcpserver/queue.go, flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/internal/preview/orchestrator.go, flai/internal/preview/evidence_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, design/system/flaiover-dashboard.md]
after: [S-1118]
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
      seconds: 528
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 62
          output: 56843
          cache_read: 9612222
          cache_write: 401164
          cost: 6.2689
    - kind: orchestrator
      seconds: 132
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 39
          output: 250
          cache_read: 1651209
          cache_write: 310580
          cost: 2.5174
draft: true
forecast:
  duration: 4h30m
  delivery: 2027-01-02T19:15:00Z
  basis: "Its own forecast of 4h30m; 30th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119 and S-1120."
  by: flai
  at: 2027-01-01T03:20:53Z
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

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1121. TH-1810 summarises the plan, which the orchestrator approved there.

- `after` S-1118: this story adds its package to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing. S-1118 waits for S-1117, so S-1117's `code-domains.md`, its target, and `scripts/test-cost.sh` are on main by then too.
- Not in `after`: S-1119 and S-1120. This story uses S-1119's test helpers and forge package, and S-1120's contract, when they are on main, and can do without them.
- Why the acceptance first: `accept.go` is the file of `cmd` most stories changed in December, 18 of 169. 121 of the 169 changed `cmd`, whose short tests take about 150 s of the close-out.
- What it can save:
  - The acceptance's tests are 14% of the lines of `cmd`'s tests, and took 40 to 45% of their time in eight recorded runs of 15 and 16 November. Those runs were not `-short`.
  - 95 of the 121 stories changed no file of the acceptance. At that share, a close-out of one could save up to about a minute.
- The layers: T-4845, then T-4818, T-4819, and T-4820. T-4845 is new. The acceptance calls code of `serve` and of the MCP server, and a package that imported those would be tested again with each change to them.
- This is not a plain move. Almost every test runs the command, and 24 functions of `accept.go` are methods on the command's `app`.
- Touches, all files:
  - Declared by planner-E-0048 and kept: every `accept*` file of `flai/cmd`, `cmd_test.go`, and `workitems_test.go` are layout. `domains.yaml` and `code-domains.md` come from S-1117. `flai-cli.md` is design.
  - Added as callers or as the home of code that moves, from a scan of the names each file uses and `flai touches suggest --refs`: `archive.go`, `branch.go`, `move.go`, `queue.go`, `stream.go`, `stream_sync.go`, and `branch_test.go` in `flai/cmd`, `queue.go` of `mcpserver`, and `agents_restart.go`, `resolvejob.go`, and `statejob.go` of `serve` with a test of theirs.
  - Added as where the shared pieces go: files of `messages`, `preview`, `sendback`, and `storygit`, with their tests.
  - Added for the tests: `accept_helpers_test.go` is a new file. `archive_test.go`, `stream_diff_test.go`, and `stream_sync_test.go` hold or run tests of the acceptance.
  - Added as a guard: `operator_text_test.go`, which reads `flai/cmd` by folder.
  - Added as design: `flaiover-dashboard.md`, 17 rows of which name the files that change.
  - Taken out, as TH-1810 asked: the declared file that commits an ADR or an issue on a story's branch. The acceptance does not use it.
  - Left out: the new package's folder, which S-1117 names, and the documents `flai touches suggest` lists, such as `docs/users/flai.md`. They change with a command's behaviour, and this story changes none.
- Forecast 4h30m, against the 3h or so `flai forecast` gives from the touches and the criteria. The tests run the command 336 times, and each is read and rewritten or split. It was 4h before T-4845 and the helpers other tests need were found.
- Delivery 2027-01-02T16:32:00Z is the playout's, moved by that difference. It counts the 25 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
