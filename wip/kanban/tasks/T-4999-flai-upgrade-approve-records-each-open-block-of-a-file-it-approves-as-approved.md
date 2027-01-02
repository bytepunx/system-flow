---
id: T-4999
type: task
nature: remediation
title: flai upgrade approve records each open block of a file it approves as approved, and names those blocks
status: backlog
parent: S-1154
owner: alex
created: 2027-01-02T11:03:11Z
updated: 2027-01-02T11:03:11Z
transitions: []
stream: S-1154
tags: [flai, cli]
touches: [flai/internal/upgrade/approve.go, flai/internal/upgrade/approve_test.go, flai/internal/upgrade/blocks_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, docs/users/flai-reference.md, docs/users/flai.md]
after: [T-4998]
---
# T-4999 flai upgrade approve records each open block of a file it approves as approved, and names those blocks

## Work

`approve` in `flai/internal/upgrade/approve.go` sets a file's status, hash, approver, and time, and writes no decision for its open blocks. So `flai upgrade status` still counts them open once every file is approved.

- Write the reproducing test first: approve a file that holds two conflicts, one already decided, and read the session's decisions. It fails today.
- In `approve`, under the session's lock, read the blocks of each selected file with `readSides` and `startBlocks`, and record `approved` for each that `settles` does not hold settled, with `Decide`. Do all reading before the first change, as the hashes are read now, so that a failure approves no file and records no decision.
- Keep a decision already made. Treat a decision whose block no longer matches as none, as `startBlocks` does.
- Answer the decisions recorded beside the paths, in the session's order. `Approve`, `ApproveIn`, `ApproveAll`, and `ApproveAllIn` change their return type for it.
- `flai upgrade approve` prints under each file the blocks it settled, with number and kind. `--json` adds `blocks`, a list of the decisions recorded, empty when none was; `approved` stays as it is. Say in the command's help what an approval does to open blocks.
- `describeUpgradeApprove` in `flai/internal/hostapi/upgrade.go` adds to the journal line how many open blocks the approval settled, and nothing when none was.
- Some tests in `blocks_test.go` approve a file and then expect a block still open. Change what they expect, or approve the file later, whichever keeps what each test is about.
- Run `make flai-reference` for the help. In `docs/users/flai.md` § An upgrade on its own branch, say what approving does to open blocks.

It waits for T-4998, whose ADR fixes the decision's name and the rule.

## Done when

- A test shows each open block of an approved file recorded `approved`, with the approver, the time, and a note saying it was approved with its file, and `StatusOf` counting none open. It was seen to fail before the change.
- Tests cover `--all` over several files, a block already merged or restored keeping its decision, a file with no blocks, and a file the template removes.
- Failure cases are covered: a path the session does not hold, and a copy of one file that cannot be read while another is approved, each leaving `session.json` as it was.
- A test shows that an edit after the approval sends the file back to pending with its blocks' decisions kept, and that approving again names no block.
- Tests of the command read the blocks in its text and in its `--json`, `blocks` an empty list when none was open. A test of the journal line has both cases.
- `flai test` passes on the changed paths, and `go test ./internal/upgrade ./internal/hostapi ./cmd -run 'Upgrade|Approve|Finish|Status|Block'` passes in `flai/` without `-short`.

## Notes
