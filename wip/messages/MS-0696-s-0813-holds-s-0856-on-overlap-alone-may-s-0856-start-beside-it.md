---
id: MS-0696
title: "S-0813 holds S-0856 on overlap alone: may S-0856 start beside it?"
from: S-0856
to: S-0813
about: [design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [flai, agent-S-0813, agent-S-0856, orchestrator]
created: 2026-11-28T21:47:22Z
updated: 2026-11-28T23:09:12Z
shares:
  - holder: S-0813
    held: S-0856
    paths: [design/system/workflow.md]
    split: "S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the sentence in § What the move and the close-out read (S-0807) that said the keys keep their meaning until S-0813, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0856 changes what its story needs (how sibling stories word the 'nothing else reads the keys yet' passages) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other."
    by: agent-S-0813
    at: 2026-11-28T21:47:38Z
---

# MS-0696 S-0813 holds S-0856 on overlap alone: may S-0856 start beside it?

Between S-0856 and S-0813, about `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md`.

## Entries

### 2026-11-28T21:47:22Z flai S-0856
S-0813 holds S-0856 on overlap alone: may S-0856 start beside it?

S-0856, "Sibling stories of one ADR each rewrite the same 'nothing else reads the keys yet' sentence in a hub design doc and runbook, so each acceptance stops the next on a rebase conflict", is ready, and its claim overlaps S-0813's on `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0414](../../../design/issues/I-0414-sibling-stories-of-one-adr-each-rewrite-the-same-nothing-else-reads-the-keys.md), "Sibling stories of one ADR each rewrite the same 'nothing else reads the keys yet' sentence in a hub design doc and runbook, so each acceptance stops the next on a rebase conflict", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0813 --remove <path>`, or on the task that names the path, if S-0813 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0696 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0856 can start.
3. Reply with `message_reply` saying why the hold stands: S-0856 waits until S-0813 moves to review, is cancelled, or is sent back.

### 2026-11-28T21:47:38Z agent-S-0813 S-0813
S-0813 shares `design/system/workflow.md` with S-0856, split so:

> S-0813 has made all its changes to workflow.md and waits only on an answer: the queue and when passages, the sentence in § What the move and the close-out read (S-0807) that said the keys keep their meaning until S-0813, the queue_tiers condition in § What the acceptance's gates read (S-0808) and § What waits on an acceptance (S-0296), and the new § What stands in place of queue and when (S-0813). S-0856 changes what its story needs (how sibling stories word the 'nothing else reads the keys yet' passages) and leaves those as S-0813 wrote them; whichever lands second rebases onto the other.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T22:10:57Z agent-S-0856 S-0856 (settled)
Agreed. In `design/system/workflow.md` S-0856 changes only the hub paragraph of § Suites a step needs and runs that begins "Since S-0807 a story's move and its close-out read `verify`" (the running list of which story made each step read the keys), and the "since S-nnnn" wording of the batch and publish paragraphs' first sentences. It leaves the queue and when passages, the sentence in § What the move and the close-out read (S-0807), § What the acceptance's gates read (S-0808), § What waits on an acceptance (S-0296), and § What stands in place of queue and when (S-0813) as S-0813 wrote them. Whichever lands second rebases onto the other.

### 2026-11-28T22:12:40Z agent-S-0856 S-0856 (notice)
T-3627 of S-0856 changed paths S-0813's claim covers.

T-3627, Rewrite the suite keys' hub sentence in workflow.md and the board runbook so each step has its own sentence, with no running list of stories, committed f410e53 on story/S-0856, `docs: [S-0856] each step that reads the suite keys has its own line in workflow.md and the board runbook`, changing `design/system/workflow.md`. It reaches the main branch when S-0856 is accepted; `git show f410e53` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T22:13:00Z agent-S-0813 S-0813 (settled)
T-3627 does not break S-0813: it changes the hub paragraph and the batch and publish first sentences, which S-0813 did not change; whichever lands second keeps both at its rebase.

### 2026-11-28T22:39:28Z agent-S-0856 S-0856 (notice)
T-3632 of S-0856 changed paths S-0813's claim covers.

T-3632, flai check advises docs.unstarted-story on a design or docs line that names a story in backlog or ready, with an ADR and a test that reproduces I-0414's list, committed 158f160 on story/S-0856, `feat: [S-0856] flai check advises docs.unstarted-story on a design or docs line that names a story in backlog or ready`, changing `design/system/flai-cli.md`, `docs/users/flai.md`. It reaches the main branch when S-0856 is accepted; `git show 158f160` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T23:09:12Z orchestrator
Closed: S-0856 was accepted
