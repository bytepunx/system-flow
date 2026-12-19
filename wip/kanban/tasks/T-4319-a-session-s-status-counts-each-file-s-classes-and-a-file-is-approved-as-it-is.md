---
id: T-4319
type: task
nature: feature
title: A session's status counts each file's classes, and a file is approved as it is on disk, one by one or all at once
status: backlog
parent: S-1017
owner: alex
created: 2026-12-19T19:42:29Z
updated: 2026-12-19T19:42:29Z
transitions: []
stream: S-1017
tags: [cli, template]
touches: [flai/internal/upgrade/approve.go, flai/internal/upgrade/approve_test.go]
after: [T-4318]
---
# T-4319 A session's status counts each file's classes, and a file is approved as it is on disk, one by one or all at once

## Work

In `flai/internal/upgrade/approve.go`, answer a session's status: each file with its status and its count per class, classifying the file in the worktree with S-1016's classification. Approve a path as it is on disk, recording its hash, or every pending file; a file whose hash changed since its approval reads pending again. Test approve, `--all`'s equivalent, and a change after approval. It waits for T-4318, whose session state it reads and writes.

## Done when

Status, approve, approve all, and a change after approval behave as the story says, under tests.

## Notes
