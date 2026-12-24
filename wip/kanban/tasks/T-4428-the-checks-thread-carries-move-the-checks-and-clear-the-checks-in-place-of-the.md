---
id: T-4428
type: task
nature: improvement
title: The checks thread carries Move the checks and Clear the checks in place of the commands
status: backlog
parent: S-1040
owner: alex
created: 2026-12-23T03:59:30Z
updated: 2026-12-23T06:31:52Z
transitions: []
stream: S-1040
tags: [cli]
touches: [flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go]
after: [T-4427]
---
# T-4428 The checks thread carries Move the checks and Clear the checks in place of the commands

## Work

Criterion 2. It waits for T-4427, whose methods the actions name.

- `checksThreadText` (`flai/internal/serve/checks_thread.go`, about lines 194–199): carry **Move the checks** with the root the thread proposes, and **Clear the checks**. Drop the commands from the operator's words.
- Say the host's refusal in the thread's own words instead of quoting it: the refusal `flai/internal/config/config.go` writes (about line 1285) names both commands, and the CLI keeps printing it (TH-1586).

## Done when

- Tests in `checks_thread_test.go` find both actions with the right root, and no `flai serve checks` in the thread's text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. The refusal paraphrased instead of quoted, approved on TH-1586.
