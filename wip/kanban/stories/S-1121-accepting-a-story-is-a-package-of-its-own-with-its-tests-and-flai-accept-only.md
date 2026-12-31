---
id: S-1121
type: story
nature: improvement
title: Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:40Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, acceptance]
touches: [flai/cmd/accept.go, flai/cmd/accept_approve_test.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_epic_test.go, flai/cmd/accept_fix_test.go, flai/cmd/accept_forge_test.go, flai/cmd/accept_formula_test.go, flai/cmd/accept_install.go, flai/cmd/accept_install_test.go, flai/cmd/accept_kluster_test.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_lock_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_merger.go, flai/cmd/accept_orchestrator_dirty_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_overlap.go, flai/cmd/accept_overlap_test.go, flai/cmd/accept_own_thread_test.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_queue_tiers_test.go, flai/cmd/accept_refusal.go, flai/cmd/accept_release_due_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_research_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_resume_test.go, flai/cmd/accept_stale_verify_test.go, flai/cmd/accept_stop.go, flai/cmd/accept_suites_test.go, flai/cmd/accept_summary_test.go, flai/cmd/accept_test.go, flai/cmd/accept_threads_test.go, flai/cmd/accept_uncommitted_test.go, flai/cmd/accept_undone_test.go, flai/cmd/accept_waiting_test.go, flai/cmd/accept_waived_test.go, flai/cmd/accept_workflow_file_test.go, flai/cmd/accept_workflow_test.go, flai/cmd/accept_worktree_test.go, flai/cmd/cmd_test.go, flai/cmd/workitems_test.go, flai/cmd/storycommit.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 17
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 31
          cache_read: 149012
          cache_write: 37683
          cost: 0.239
draft: true
forecast:
  duration: 4h
  delivery: 2027-01-02T23:07:00Z
  basis: "Its own forecast of 4h; 26th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118, S-1119 and S-1120."
  by: flai
  at: 2026-12-31T13:20:53Z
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

## Notes

- `flai/internal/preview` already works out what an acceptance would do, and `flai/internal/sendback` holds the send-back. This package does what the preview describes, and uses both.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1118: this story adds its package to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing.
- Why the acceptance first: `accept.go` is the file of `cmd` most stories changed in December, 18 of 169. The `accept*` files are 3,500 lines of source and 10,200 of tests, 14% of `cmd`'s tests. 121 of the 169 stories changed `cmd`, whose short tests take about 150 s of the close-out.
- This is not a plain move. The tests run commands through `cmd`'s helpers, and 24 functions of `accept.go` are methods on the command's `app`. So the work is one task to take the logic out and one to take the tests out.
- Touches: every `accept*` file of `flai/cmd` is layout, and so are the helpers `cmd_test.go`, `workitems_test.go`, and `storycommit.go`. The new package's folder does not exist yet, so it is not claimed.
- Forecast 4h, against the 2h6m `flai forecast` gives from the touches and the criteria. It is no plain move: 10,200 lines of tests that run commands are read one by one and moved or split.
- Delivery 2027-01-02T20:52:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
