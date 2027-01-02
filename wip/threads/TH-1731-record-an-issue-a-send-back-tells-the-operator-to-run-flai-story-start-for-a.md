---
id: TH-1731
title: "Record an issue: a send-back tells the operator to run flai story start for a story with harness none, with no button and no shell-list row"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-29T23:31:34Z
updated: 2027-01-02T09:15:55Z
---

# TH-1731 Record an issue: a send-back tells the operator to run flai story start for a story with harness none, with no button and no shell-list row

On design/system/flai-cli.md.

## Entries

### 2026-12-29T23:31:34Z orchestrator
**Recommended:** record this as a new issue, with no story yet. It does not hold S-1073, which I enqueued at `e0340a91`: I-0564 names two other commands, and both are fixed there.

**What happens:** on a story whose harness is `none`, `StoryAgentCanRun` returns the words of `ElsewhereRefusal` in `flai/internal/harness/harness.go`: "start it yourself with `flai story start S-nnnn`". S-1073 now puts that reason on the send-back's thread, through `AgentRefusedText` in `flai/internal/serve/resolvejob.go`. Before, it reached only the job's log.

**The gap:** the words carry no button, and `docs/operators/index.md` § What you still do in a shell has no row for `flai story start`. ADR-0402 asks for one or the other. S-1073's verifier reports that the operator-text guard does not read `flai/internal/harness`, so no test catches it.

**How often:** only when a story with harness `none` is sent back over a rebase conflict that the merger could not take.

**What would fix it:** a row in the shell list, since such an agent runs where flai cannot start it, and the guard reading `flai/internal/harness`.

**Alternative:** leave it unrecorded, if you use no story with harness `none`.

Recording issues is outside my permissions, so this one is yours to record.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-02T09:06:58Z delegate (decision)
Verdict: The send-back that tells the operator to start a story by hand, with no button, is recorded as an issue, with no story yet.

Class: routine

Choice: Recorded as I-0645, with no story yet. The orchestrator can record such a gap itself from now on: its role file already lists `flai issue new` and `flai issue bump`, and the draft S-1238 adds the rule that says when.

No act: nothing is left for the operator to carry out.

Passed over:

- Leave it unrecorded: it would be written only on this thread
- Write a story now: no case of it is known

Reason: It happens only to a story whose agent flai does not start, sent back over a conflict the merger could not take. Recording it keeps it from being lost, and a second case would earn it a story. Until then the text is right, and only the button is missing.

No source: this decision rests on none.

### 2027-01-02T09:15:55Z orchestrator
Resolved: The gap is recorded as I-0645, with no story yet, as the delegate decided on 2027-01-02. Nothing was left to do here. The draft S-1238 covers when the orchestrator records such a gap itself.
