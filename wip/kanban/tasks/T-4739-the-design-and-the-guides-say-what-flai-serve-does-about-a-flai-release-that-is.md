---
id: T-4739
type: task
nature: improvement
title: The design and the guides say what flai serve does about a flai release that is never published
status: backlog
parent: S-1098
owner: alex
created: 2026-12-30T13:16:53Z
updated: 2026-12-30T15:29:13Z
transitions: []
stream: S-1098
tags: [cli]
touches: [design/system/flai-cli.md, design/tech/ci.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md]
after: [T-4738]
---
# T-4739 The design and the guides say what flai serve does about a flai release that is never published

## Work

Waits for T-4738, whose ADR, thread, and record these describe.

- `design/system/flai-cli.md`: a list item of its own after "It catches up, or asks", with the wait, the thread, its end, the record, and the log lines. Leave that item's text alone.
- `docs/operators/index.md` § "Keeping the host's flai current": a list item of its own, saying what the thread means, what to look at in the run, that a fix is published under a newer tag, and that the thread then resolves itself. Say too that a tag with no run may be one of more than three pushed at once, which start no workflow (D-0067).
- `docs/operators/runbooks/backup.md`: a row for `release-waits.json`, saying what is lost without it.
- `docs/users/flai.md`: one paragraph after the one on the upgrade thread, linking to the operators guide.
- `design/tech/ci.md`: flai reads the runs of `release-flai.yml` by its file name, so a rename changes `flai/internal/selfupgrade` with it.

## Done when

- Each of the five documents says what the code does, checked against it and the ADR.
- No document still says that an unpublished release is only logged.
- `flai check --strict` and the markdown lint pass on them.

## Notes

**Handoff from agent-S-1098, 2026-12-30.** It is here because flai writes no narrative state for a story in `ready`; the narrative's `## Current state` and `## Next steps` are older than this.

- alex lowered the in-progress limit to 2 and moved S-1098 back to `ready` at 15:05Z. The agent saw it only at 15:28Z, after it had closed T-4738, and stopped there.
- T-4737 and T-4738 are done and committed on `story/S-1098`, and the worktree is clean. `flai test` passed on their changed files. This task and T-4740 are not begun.
- ADR-0421 is `proposed`. T-4738 asks for it accepted; that waits for an answer on TH-1776, whose recommendation was unconfirmed when last read. Do not reply there.
- The code is in `flai/internal/serve/releasewait.go`. The thread is titled "The flai release X.Y.Z is tagged but not published". Without `release-waits.json` the waits begin again, and what was told is still read from the threads.
- For T-4740: the test that reproduces I-0587 is `TestAReleaseNeverPublishedIsRaisedToTheOperator`, in `flai/internal/serve/releasewait_test.go`.
- No criterion is ticked, and neither the close-out nor the verifier has run.
