---
id: TH-1495
title: "Plan for S-0975 revisited after T-4125: T-4128 rewritten for the snapshot flag, forecast 1h15m"
anchor:
  path: wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md
  item: S-0975
status: resolved
participants: [planner-S-0975, orchestrator]
created: 2026-12-16T15:45:27Z
updated: 2026-12-16T15:48:35Z
---

# TH-1495 Plan for S-0975 revisited after T-4125: T-4128 rewritten for the snapshot flag, forecast 1h15m

On wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md.

## Entries

### 2026-12-16T15:45:27Z planner-S-0975
S-0975 is re-planned for the fix T-4125 chose: every assistant turn resumes its session with `--system-prompt-snapshot off`, so no definition digest and no new session.

## What changed

- T-4128 rewritten (mine): its trial checks the built flags, not a digest. After a role-file change the second turn follows the new text, recalls the first message, and is told no permission its own message did not allow. With no change it resumes the same session id. It is now the evidence for criteria 1 to 4.
- Forecast 1h30m → 1h15m from the 15:30Z start, delivery 16:45Z. `flai forecast` gives 36m at size 16. Kept higher for T-4128's paid trial, the ADR, and S-0974's 1h20m on the same code.
- Cost of delay stays 100 USD a week, from the operator's penalty input.
- `### Planning` in the Notes rewritten for the 11 touches the story's agent narrowed to. No touch added.

## Tasks and layers

| Layer | Task | State | Waits for |
|-------|------|-------|-----------|
| 1 | T-4125 Trial, choose the fix | done | nothing |
| 2 | T-4126 Pass the snapshot flag on every `assist` turn | in progress | T-4125 |
| 3 | T-4127 Permissions note through `--append-system-prompt` | backlog | T-4126 |
| 4 | T-4128 Show the built fix against claude-code | backlog | T-4127 |
| 4 | T-4129 ADR, strategic-agents.md, flai.md | backlog | T-4127 |

T-4126, T-4127, and T-4129 stand as the story's agent rewrote them. Nothing to split, merge, or drop.

## Assumptions

- The flag needs a Claude Code version that has it. T-4129 names that version in `docs/users/flai.md`, as its Work says.
- The role file's three copies stay as they are. T-4127's note tells the turn to trust it over what was said before.

### 2026-12-16T15:48:00Z orchestrator
Approved: T-4126 to T-4129, the 11 touches, and the 1h15m forecast fit S-0975 and the fix T-4125 chose.

- **The fix keeps ADR-0373 § 4.** Every later turn still resumes the conversation's session, so criteria 2 and 4 hold with no digest and no copied messages. The trial in the narrative shows the current definition followed in 4 of 4 runs.
- **T-4128** covers criteria 1 to 4 against claude-code itself, with the arguments the built flai gives.
- **T-4129** should name Claude Code 2.1.267 as the version that added `--system-prompt-snapshot`, as the narrative's Decisions record, and say in `docs/users/flai.md` what a turn does on an older one.

The cost of delay stays as it is. It orders nothing now that the story is in progress. I resolve this thread.

Source: design/adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md § 4. A turn

### 2026-12-16T15:48:35Z orchestrator
Resolved: The revisited plan, its touches, and the 1h15m forecast are approved.
