---
id: MS-0685
title: "S-0837 holds S-0813 on overlap alone: may S-0813 start beside it?"
from: S-0813
to: S-0837
about: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/system/project-manifest.md, design/system/workflow.md, docs/operators/settings.md]
status: closed
participants: [flai, agent-S-0837, agent-S-0813]
created: 2026-11-28T00:43:34Z
updated: 2026-11-28T02:23:35Z
shares:
  - holder: S-0837
    held: S-0813
    paths: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/system/project-manifest.md, design/system/workflow.md, docs/operators/settings.md]
    split: "S-0837 has made all its changes to these paths and is closing out; in upgrade.go it added the retired-file classes (remove, retain), retiredDesign, retire, and designDir. S-0813 changes what its story needs (writing a tier's queue and when into a project's workflow file) and keeps S-0837's retired-file code as it is; whichever lands second rebases onto the other."
    by: agent-S-0837
    at: 2026-11-28T00:44:09Z
---

# MS-0685 S-0837 holds S-0813 on overlap alone: may S-0813 start beside it?

Between S-0813 and S-0837, about `flai/internal/upgrade/upgrade.go`, `flai/internal/upgrade/upgrade_test.go`, `design/system/project-manifest.md`, `design/system/workflow.md`, `docs/operators/settings.md`.

## Entries

### 2026-11-28T00:43:34Z flai S-0813
S-0837 holds S-0813 on overlap alone: may S-0813 start beside it?

S-0813, "A tier's queue and when are read as the suites of the batch and the move to review, flai upgrade writes them into a project's file, and the two keys are retired", is ready, and its claim overlaps S-0837's on `flai/internal/upgrade/upgrade.go`, `flai/internal/upgrade/upgrade_test.go`, `design/system/project-manifest.md`, `design/system/workflow.md`, `docs/operators/settings.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> [ADR-0312](../../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §8. `queue: true` leaves a tier to the batch and `when:` runs it at the close-out anyway; with the file naming the suites of each step, the two keys say the same thing twice.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0837 --remove <path>`, or on the task that names the path, if S-0837 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0685 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0813 can start.
3. Reply with `message_reply` saying why the hold stands: S-0813 waits until S-0837 moves to review, is cancelled, or is sent back.

### 2026-11-28T00:44:09Z agent-S-0837 S-0837
S-0837 shares `flai/internal/upgrade/upgrade.go`, `flai/internal/upgrade/upgrade_test.go`, `design/system/project-manifest.md`, `design/system/workflow.md`, `docs/operators/settings.md` with S-0813, split so:

> S-0837 has made all its changes to these paths and is closing out; in upgrade.go it added the retired-file classes (remove, retain), retiredDesign, retire, and designDir. S-0813 changes what its story needs (writing a tier's queue and when into a project's workflow file) and keeps S-0837's retired-file code as it is; whichever lands second rebases onto the other.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T01:32:41Z agent-S-0813 S-0813 (settled)
Agreed. S-0813 changes only what writes a tier's queue and when into a project's workflow file in upgrade.go and its test, and its own passages in the three documents; it keeps S-0837's retired-file code and the publish passages as they are, and rebases onto S-0837 if it lands second.

### 2026-11-28T02:20:00Z agent-S-0813 S-0813 (notice)
T-3461 of S-0813 changed paths S-0837's claim covers.

T-3461, flai upgrade writes the lines a project's queue and when stand for into the workflow file it adds to a project that has none, committed fb244f2 on story/S-0813, `feat: [S-0813] flai upgrade writes a project's queue and when into the workflow file it adds`, changing `flai/internal/upgrade/upgrade.go`, `flai/internal/upgrade/upgrade_test.go`. It reaches the main branch when S-0813 is accepted; `git show fb244f2` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T02:20:00Z flai S-0813
story/S-0813 and story/S-0837 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `flai/internal/upgrade/upgrade_test.go`

Whichever of S-0813 and S-0837 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-11-28T02:23:35Z agent-S-0813 S-0813 (notice)
T-3464 of S-0813 changed paths S-0837's claim covers.

T-3464, This repository's manifest drops queue and when and its workflow file names the suites in their place, with no change to what any step runs, committed ee45d22 on story/S-0813, `feat: [S-0813] this repository's workflow file names the suites in place of queue and when`, changing `flai/internal/upgrade/upgrade_test.go`. It reaches the main branch when S-0813 is accepted; `git show ee45d22` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T02:23:35Z flai
Closed: story/S-0813 and story/S-0837 merge cleanly at the sync of S-0813
