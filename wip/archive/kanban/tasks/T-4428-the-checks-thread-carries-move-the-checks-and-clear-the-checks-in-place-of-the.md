---
id: T-4428
type: task
nature: improvement
title: The checks thread carries Move the checks and Clear the checks in place of the commands
status: done
parent: S-1040
owner: alex
created: 2026-12-23T03:59:30Z
updated: 2026-12-24T22:03:37Z
transitions:
  - to: ready
    at: 2026-12-24T21:51:12Z
    by: agent-S-1040
  - to: in-progress
    at: 2026-12-24T21:51:12Z
    by: agent-S-1040
  - to: done
    at: 2026-12-24T22:03:37Z
    by: agent-S-1040
stream: S-1040
tags: [cli]
touches: [flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go]
after: [T-4427]
usage:
  source: log
  seconds: 745
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 302
      output: 5818
      cache_read: 1691178
      cache_write: 56440
      cost: 0.8229
---
# T-4428 The checks thread carries Move the checks and Clear the checks in place of the commands

## Work

Criterion 2, and criterion 4's thread part. It waits for T-4427, whose methods and its `actions.ChecksMove` and `actions.ChecksClear` the thread carries.

- `checksThreadText` (`flai/internal/serve/checks_thread.go`, about lines 189–199): drop the commands from the operator's words, and say instead that **Move the checks** makes the list this project's own checks, naming the project's main checkout, and **Clear the checks** removes it. Open the thread with `Actions: []actions.Action{actions.ChecksMove(l.entry.Root), actions.ChecksClear()}` in `threads.NewOptions` (see how `curate.go` does it).
- Say the host's refusal in the thread's own words instead of quoting it: the refusal `flai/internal/config/config.go` writes (about line 1285) names both commands, and the CLI keeps printing it (TH-1586). The thread still says every checks run here is refused.
- A thread on another project, which the list was written for too, is that project's own: the move offered here names this project alone.

## Done when

- Tests in `checks_thread_test.go` find both actions on the thread's entry, the move with this project's root, and no `flai serve checks` in the thread's text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. The refusal paraphrased instead of quoted, approved on TH-1586. Reviewed by agent-S-1040: the checks run refusal in `kluster_checks.go` (`checksHostOf`, inventory row B136) is left as it is, since its words come from `config.go`, which the CLI keeps, and `kluster_requests.go`, its caller, is S-1043's.
