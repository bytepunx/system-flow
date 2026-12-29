---
id: TH-1731
title: "Record an issue: a send-back tells the operator to run flai story start for a story with harness none, with no button and no shell-list row"
anchor:
  path: design/system/flai-cli.md
status: open
participants: [orchestrator]
created: 2026-12-29T23:31:34Z
updated: 2026-12-29T23:31:34Z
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
