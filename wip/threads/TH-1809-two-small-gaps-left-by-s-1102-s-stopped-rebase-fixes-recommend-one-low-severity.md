---
id: TH-1809
title: "Two small gaps left by S-1102's stopped-rebase fixes; recommend one low-severity issue and no story yet"
anchor:
  path: design/system/workflow.md
status: open
participants: [orchestrator]
created: 2026-12-31T13:39:45Z
updated: 2026-12-31T13:39:45Z
---

# TH-1809 Two small gaps left by S-1102's stopped-rebase fixes; recommend one low-severity issue and no story yet

On design/system/workflow.md.

## Entries

### 2026-12-31T13:39:45Z orchestrator
**Recommended:** record these two gaps as one low-severity issue, with no story yet. They do not hold S-1102, which I approved for the validating lane at `e3ea323d0`. Creating the issue is yours.

S-1102 makes sure that a story in review whose rebase stopped on conflicts always has someone who can settle it. Its review found both criteria met. The gaps come from reading the code; nobody has reproduced them.

## The gaps

1. **A conflict without markers can be staged unsettled.** When a story's agent asks for its close-out, flai serve stages the conflicting files on the agent's behalf. It first checks that none still holds a conflict marker. A binary file, or a file one side deleted and the other changed, has no markers, so it passes that check even if the agent never looked at it. The story's version of the file could then be lost. The check is `unsettledPaths` in `flai/internal/serve/closeoutcontinue.go`.
2. **A stalled merge is handed over only once.** When the merger, the agent that settles conflicts, can no longer finish a rebase, flai serve asks for a job that hands it to the story's agent. It marks the merge as asked as soon as the request is written. If that job is refused or ends without the handover, flai serve does not ask again while the merge stays stalled, until it restarts. The story then waits in review. This is `lookStalled` in `flai/internal/serve/mergestall.go`.

## Why no story yet

- Each needs an unusual case, and no story is known to have met one.
- For the first, ADR-0428, which lands with S-1102, takes the agent's request as its word that the conflicts are settled. A fix could name such files on the thread the agent reads, and refuse one that is unchanged since the stop.

**Alternative:** draft a remediation story now, if losing a file's change silently is a risk you do not want to leave open.
