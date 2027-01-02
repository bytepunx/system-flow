---
id: T-5002
type: task
nature: remediation
title: I-0506 is closed with what ended it
status: backlog
parent: S-1154
owner: alex
created: 2027-01-02T11:04:01Z
updated: 2027-01-02T11:04:10Z
transitions: []
stream: S-1154
tags: [issues]
touches: [design/issues/I-0506-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md, design/issues/summary.md]
after: [T-5000, T-5001]
---
# T-5002 I-0506 is closed with what ended it

## Work

Close I-0506 from the story's worktree with `flai issue close I-0506 --reason "<reason>"`. The reason names both halves of the issue and what ended each:

- an approval now settles a file's open blocks and names them, and the merge commit lists the file;
- the new ADR keeps the names `--approve` and `approved` in place of ADR-0398's `--erase` and `erased`.

It waits for T-5000 and T-5001, since the issue is closed once its whole cause is gone.

## Done when

- I-0506's file says `status: closed`, with a reason that names the ADR and the tests that reproduce the cause.
- `design/issues/summary.md` no longer lists I-0506 as open.
- `flai check --strict` passes.

## Notes
