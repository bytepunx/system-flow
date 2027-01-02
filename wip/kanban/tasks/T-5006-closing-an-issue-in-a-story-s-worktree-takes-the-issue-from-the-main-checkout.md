---
id: T-5006
type: task
nature: improvement
title: Closing an issue in a story's worktree takes the issue from the main checkout when main never committed it
status: backlog
parent: S-1155
owner: alex
created: 2027-01-02T11:07:49Z
updated: 2027-01-02T11:07:49Z
transitions: []
stream: S-1155
tags: [flai, mcp]
touches: [flai/internal/issues/bring.go, flai/internal/issues/bring_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, docs/users/flai-reference.md]
after: [T-5005]
---
# T-5006 Closing an issue in a story's worktree takes the issue from the main checkout when main never committed it

## Work

An issue written after a story's branch was cut, or whose commit at the start failed, is still missing from the worktree. `issue_close` then says to run `flai stream sync` first, which cannot bring a file main never committed, and `flai issue close` says only that the issue is not found. Do what T-5003's first ADR decides:

- Add one function in a new file, `flai/internal/issues/bring.go`, that both callers use when the worktree lacks the issue. It looks in the main checkout and answers one of three cases:
  - The file is there and untracked: it copies the file to the same path in the worktree, and the close goes on.
  - The file is committed on main: it copies nothing, and the refusal says to run `flai stream sync` first.
  - The file is in neither place: the refusal is today's "not found", without the advice to sync.
- Call it from `issueClose` in `flai/internal/mcpserver/issues.go` and from the close command in `flai/cmd/issue.go`, before anything is written. The command closes only in the checkout it runs in, so it does this only when that is a story's worktree. Both then write `summary.md` and commit as they do now, and the command's text and the tool's answer say that the file came from the main checkout.
- Main's copy is left as it is. An acceptance commits it, and the rebase merges the two, as T-5005 makes it.
- Say it in the command's help, and write `docs/users/flai-reference.md` again with `make flai-reference`.

Only the close changes. `issue_bump` in a worktree keeps its refusal, since I-0511 does not report it.

It waits for T-5005: the copy this makes lands only once a rebase merges a file both sides added, and both tasks write `docs/users/flai-reference.md`.

## Done when

- A test that runs real git closes, with `issue_close` and `commit`, an issue written in the main checkout after the branch was cut. The close is one commit on the branch, holding the issue and `summary.md`. After main commits its open copy, `flai stream sync` finishes and the issue is closed.
- The same close through `flai issue close --commit` in the worktree has a test.
- Tests cover each refusal: the issue is committed on main since the branch was cut, it is in neither checkout, it is closed already in the main checkout, and the main checkout's design folder cannot be read, as in a story's container. Each refusal writes nothing and says what to do.
- A close whose markdown lint or commit fails says so, and a second try does not fail because the file was copied.
- A close in the main checkout works as before.
- `flai test` passes on the changed paths, `TestReferenceIsCurrent` among them.

## Notes
