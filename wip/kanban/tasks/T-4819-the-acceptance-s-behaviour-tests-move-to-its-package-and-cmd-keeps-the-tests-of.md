---
id: T-4819
type: task
nature: improvement
title: The acceptance's behaviour tests move to its package, and cmd keeps the tests of flags, words, and exit codes
status: backlog
parent: S-1121
owner: agent
created: 2026-12-31T13:02:03Z
updated: 2027-01-02T10:14:49Z
transitions: []
stream: S-1121
tags: [cli]
touches: [flai/cmd/accept_approve_test.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_epic_test.go, flai/cmd/accept_fix_test.go, flai/cmd/accept_forge_test.go, flai/cmd/accept_formula_test.go, flai/cmd/accept_install_test.go, flai/cmd/accept_kluster_test.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_lock_test.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_orchestrator_dirty_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_overlap_test.go, flai/cmd/accept_own_thread_test.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_queue_tiers_test.go, flai/cmd/accept_release_due_test.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_research_test.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_resume_test.go, flai/cmd/accept_stale_verify_test.go, flai/cmd/accept_suites_test.go, flai/cmd/accept_summary_test.go, flai/cmd/accept_test.go, flai/cmd/accept_threads_test.go, flai/cmd/accept_uncommitted_test.go, flai/cmd/accept_undone_test.go, flai/cmd/accept_waiting_test.go, flai/cmd/accept_waived_test.go, flai/cmd/accept_workflow_file_test.go, flai/cmd/accept_workflow_test.go, flai/cmd/accept_worktree_test.go, flai/cmd/accept_helpers_test.go, flai/cmd/archive_test.go, flai/cmd/stream_diff_test.go, flai/cmd/stream_sync_test.go, flai/cmd/cmd_test.go, flai/cmd/workitems_test.go, flai/domains.yaml, flai/cmd/accept_agreement_test.go, flai/cmd/accept_delegate_settings_test.go, flai/internal/accept/accept_test.go]
after: [T-4818]
---
# T-4819 The acceptance's behaviour tests move to its package, and cmd keeps the tests of flags, words, and exit codes

## Work

Criteria 3 to 6. Its place in the plan: after the logic has moved, since the tests call the new package.

Go through the 38 test files. A test of what an acceptance decides or writes moves and calls the package. A test of a flag, of words printed, of an exit code, or of `--json` stays. A test of both is split. Put the project and git helpers the moved tests need in a package of test helpers that `delivery` may import, such as `flai/internal/gittest`.

Keep a list in the narrative: each test function, where it went, and, for one that is gone, the test that covers its case.

## Done when

- The list accounts for every test function there was before.
- The moved tests cover the refusals as well as the landing: a criterion neither ticked nor waived, a stale verify, an open thread, a rebase that conflicts, a main checkout whose files the story would overwrite, and an acceptance resumed after a stop.
- `cmd` has a test for each exit code `flai accept` gives, and one of `--json` for a refusal, a send-back, and a landing.
- The tests of both packages pass, those that need real git too.

## Notes

Added by planner-S-1121 on 2026-12-31, from a scan of the test files:

- **The tests to account for are not all named `Test`.** The 36 files hold 160 functions named `Test` and 35 named `test`, which a parent runs through `together`. A search for `func Test` misses the 35.
- **Some are in other files.** Parents in `stream_sync_test.go` run 20 tests of the acceptance. Three of those are in that file, with fixtures the others share. `stream_diff_test.go` holds two more, and a parent in `archive_test.go` runs one.
- **Almost every test runs the command.** The 36 files run it 336 times and name `--json` 74 times. So a move is a rewrite of the call and of what it checks, not a `git mv`.
- **The parents set `FLAI_AGENT` for the process.** A moved test can give the author in the package's own value, and then needs no parent.
- **Other tests of `cmd` use about 30 helpers that these files define,** such as `orchestratedStoryInReview`, `mergeQueueOn`, `researchProject`, `klusterOn`, `storyFile`, and `commitOnMain`. Keep those in `flai/cmd/accept_helpers_test.go` under their names, so that the other test files do not change.
- **Move the slowest tests first.** The gain is in the time that leaves `cmd`, not in the number of tests. Where a test is split, leave in `cmd` the half that needs no repository.

Added by planner-E-0048 on 2027-01-02:

- **Not the forge split's helpers.** `flai/internal/serve/servetest` is in the domain `serve`, and the domain check judges test files too. An exception for it would break criterion 6.
- **Two test files are new since the plan:** `accept_agreement_test.go` and `accept_delegate_settings_test.go`. The counts above are those of the 36 files of 2026-12-31, so count again at the start.

Added on 2027-01-02 by planner-S-1121, which counted again at the commit of flai 1.144.3:

- **The counts now:** the 38 files hold 176 functions named `Test` and 36 named `test`. `stream_sync_test.go` still holds three tests of the acceptance itself.
