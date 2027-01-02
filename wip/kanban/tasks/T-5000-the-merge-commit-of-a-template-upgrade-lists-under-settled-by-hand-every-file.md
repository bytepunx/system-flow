---
id: T-5000
type: task
nature: remediation
title: The merge commit of a template upgrade lists under Settled by hand every file with a settled block
status: backlog
parent: S-1154
owner: alex
created: 2027-01-02T11:03:21Z
updated: 2027-01-02T11:03:21Z
transitions: []
stream: S-1154
tags: [flai, cli]
touches: [flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, docs/users/flai.md]
after: [T-4999]
---
# T-5000 The merge commit of a template upgrade lists under Settled by hand every file with a settled block

## Work

`finishSettled` in `flai/internal/upgrade/finish.go` lists a file under "Settled by hand" only when its content on the branch differs from the template as applied. A file whose block was approved as it is on disk keeps the template's text, so the summary leaves it out. ADR-0398 §7 says the summary names it, and the second half of I-0506's first instance is this.

- Write the reproducing test first: approve a file that holds a conflict without changing it, finish, and look for the file under "Settled by hand". It is not there today.
- Make `finishSettled` also list each of the session's files with a block whose decision settles it: `merged`, `restored`, or `approved`. Read the blocks as `approve` does, so that a decision whose block no longer matches does not count.
- Keep the files it lists today, each file once, in the session's order. A file that main changed meanwhile is listed when it has a settled block.
- Read the blocks before anything lands. A failure to read them refuses the finish, with main as it was.
- Say in the help of `flai upgrade finish` and in `docs/users/flai.md` what "settled by hand" lists, and run `make flai-reference`.

It waits for T-4999, which records the decisions this reads and changes the same package and the same help file.

## Done when

- A real-git test finishes a session whose conflict was approved as it is on disk, and the merge commit's message and the answer's `settled` both name the file. It was seen to fail before the change.
- Tests cover a file with a merged block, a file whose only decision is stale, which is not listed for it, a file both changed and decided, listed once, and a session with no blocks, whose message has no "Settled by hand".
- A test shows that a copy that cannot be read refuses the finish, with main's head unchanged and the session still open.
- The tests of `finish_test.go` that were there pass as they were.
- `flai test` passes on the changed paths, and `go test ./internal/upgrade ./cmd -run 'Upgrade|Finish|Summary'` passes in `flai/` without `-short`.

## Notes
