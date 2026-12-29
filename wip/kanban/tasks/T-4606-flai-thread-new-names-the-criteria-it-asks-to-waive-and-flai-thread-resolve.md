---
id: T-4606
type: task
nature: improvement
title: flai thread new names the criteria it asks to waive, and flai thread resolve refuses a silent resolve with exit 4 and its action
status: backlog
parent: S-1075
owner: alex
created: 2026-12-28T23:57:47Z
updated: 2026-12-28T23:57:47Z
transitions: []
stream: S-1075
tags: [cli]
touches: [flai/cmd/thread.go, flai/cmd/thread_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4605]
---
# T-4606 flai thread new names the criteria it asks to waive, and flai thread resolve refuses a silent resolve with exit 4 and its action

## Work

In `flai/cmd/thread.go`:

- `flai thread new` takes `--ask-waiver 2,3`, the numbers `flai criteria list` prints. It passes them to `threads.New` and needs `--on` a story.
- `flai thread resolve <id>` turns the threads package's refusal into exit 4. With `--json` it prints `{"refused": {"id", "reason", "actions"}}`, as `flai accept` does (`flai/cmd/accept_resolve.go`), so the host API passes the action on. Without `--json` it prints the refusal, and may name `flai criteria waive` and `--reason` for a person in a shell.
- A resolve that passes prints which named criteria are waived and which are not. `flai thread show` prints what the thread asks to waive, with each criterion's state.
- The help of `new` and `resolve` says all of this.

`docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` are generated from the help: write them again with `make flai-reference`, which `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` check.

It waits for T-4605, whose option, refusal, and state it uses.

## Done when

- Tests in `flai/cmd/thread_test.go` cover the flag, a number that names no criterion, a thread not on a story, and the refused resolve: exit 4, its JSON with the action, and the thread left open.
- Tests cover the resolve that passes once the criteria are waived, and the one that passes with `--reason`.
- `flai thread resolve --finished` still resolves such a thread on a finished story.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1075.
