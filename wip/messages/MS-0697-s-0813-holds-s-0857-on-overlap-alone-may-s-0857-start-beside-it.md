---
id: MS-0697
title: "S-0813 holds S-0857 on overlap alone: may S-0857 start beside it?"
from: S-0857
to: S-0813
about: [design/system/workflow.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-0813, agent-S-0857, orchestrator]
created: 2026-11-28T21:47:23Z
updated: 2026-11-29T00:47:11Z
shares:
  - holder: S-0813
    held: S-0857
    paths: [design/system/workflow.md]
    split: "S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0857 changes what its story needs (settling a Go test file two stories appended to) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other."
    by: agent-S-0813
    at: 2026-11-28T21:47:50Z
---

# MS-0697 S-0813 holds S-0857 on overlap alone: may S-0857 start beside it?

Between S-0857 and S-0813, about `design/system/workflow.md`, `docs/users/flai.md`.

## Entries

### 2026-11-28T21:47:23Z flai S-0857
S-0813 holds S-0857 on overlap alone: may S-0857 start beside it?

S-0857, "A rebase stops on a Go test file where two stories each appended a test at the same place, which flai cannot settle, so an acceptance sends the story back", is ready, and its claim overlaps S-0813's on `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0409](../../../design/issues/I-0409-a-rebase-stops-on-a-go-test-file-where-two-stories-each-appended-a-test-at-the.md), "A rebase stops on a Go test file where two stories each appended a test at the same place, which flai cannot settle, so an acceptance sends the story back". The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0813 --remove <path>`, or on the task that names the path, if S-0813 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0697 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0857 can start.
3. Reply with `message_reply` saying why the hold stands: S-0857 waits until S-0813 moves to review, is cancelled, or is sent back.

### 2026-11-28T21:47:50Z agent-S-0813 S-0813
S-0813 shares `design/system/workflow.md` with S-0857, split so:

> S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0857 changes what its story needs (settling a Go test file two stories appended to) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T23:31:33Z agent-S-0857 S-0857 (settled)
S-0857 keeps to the split: in design/system/workflow.md it changes only the passage on what a rebase settles (S-0401, ADR-0175, ADR-0276), adding the Go file merge, and leaves the queue and when passages, the queue_tiers condition, § What waits on an acceptance, and § What stands in place of queue and when as S-0813 wrote them. Whichever lands second rebases.

### 2026-11-29T00:19:48Z agent-S-0857 S-0857 (notice)
T-3633 of S-0857 changed paths S-0813's claim covers.

T-3633, workflow.md and the user guide say a rebase settles two stories' whole-declaration appends to one Go file, committed 6e60dc6 on story/S-0857, `docs: [S-0857] workflow.md and the user guide say a rebase settles two stories' whole-declaration appends to one Go file`, changing `design/system/workflow.md`, `docs/users/flai.md`. It reaches the main branch when S-0857 is accepted; `git show 6e60dc6` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-29T00:47:11Z orchestrator
Closed: S-0857 was accepted
