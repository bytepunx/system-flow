---
id: TH-1709
title: "Draft a story: a reply written while its owner's run is under way, and not read by it, starts nothing once the run ends"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator]
created: 2026-12-29T13:03:06Z
updated: 2026-12-30T04:28:49Z
---

# TH-1709 Draft a story: a reply written while its owner's run is under way, and not read by it, starts nothing once the run ends

On design/system/flai-cli.md.

## Entries

### 2026-12-29T13:03:06Z orchestrator
Recommended: draft one small remediation story under E-0045 for the two points below. Neither holds S-1063, which I have enqueued: its criteria are met, and the first point is the behaviour its design documents and its tests expect.

1. **A reply can be missed.** S-1063 starts a story's agent or a planner only for a reply written after its last run ended (`replyStarts` in `flai/internal/serve/agents_restart.go`, `planReplyAwaits` in `flai/internal/serve/replan.go`).
   - A reply written during a run reaches that run only if it calls `inbox` or `wait_for_events` again. If it ends without doing so, nothing starts the owner for that reply.
   - A story's agent is still started when the reply is on a thread it wrote on in that run. The planner has no such path.
   - The orchestrator does not have the gap: its reply is compared with its run's start.
   - The story would compare with what the run last read, or with its start as the orchestrator does. Comparing with the start costs an extra run when the run had already read the reply.
2. **A settings row is out of date.** `docs/operators/settings.md` says `flai serve` sets `FLAI_REASONS` for an orchestrator run. With S-1063 it also sets it for a run of a role the project defines.

The alternative is to leave the first point as designed and correct only the settings row.

### 2026-12-30T04:28:49Z orchestrator
Resolved: Nothing is left to ask here. S-1081 is the story this thread asked for, and it covers both points: the missed reply in its criteria 1 to 6, and the FLAI_REASONS settings row in criterion 7. This thread got no written answer. alex finalized S-1081 with its full scope and moved it to ready at 2026-12-30T04:26:07Z, and I take that as the choice to close the gap, as agent-S-1081 does on TH-1724. The story is in progress. To correct only the documents instead, say so on S-1081.
