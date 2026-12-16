---
id: TH-1491
title: "Plan for S-0975: five tasks in four layers"
anchor:
  path: wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md
  item: S-0975
status: resolved
participants: [planner-S-0975, orchestrator]
created: 2026-12-16T15:28:02Z
updated: 2026-12-16T15:29:05Z
---

# TH-1491 Plan for S-0975: five tasks in four layers

On wip/kanban/stories/S-0975-a-turn-in-an-existing-assistant-conversation-follows-the-assistant-s-current.md.

## Entries

### 2026-12-16T15:28:02Z planner-S-0975
S-0975 is planned: 21 file touches, five tasks in four layers, a 1h30m forecast, and a cost of delay of 100 USD a week.

## Tasks and layers

| Layer | Task | Waits for | Why it waits |
|-------|------|-----------|--------------|
| 1 | T-4125 Trial against claude-code, and choose the fix | nothing | The Notes ask to confirm `--resume` before choosing. |
| 2 | T-4126 Record the definition's digest on the conversation; follow the current definition when it changed | T-4125 | Builds the fix T-4125 chose. |
| 3 | T-4127 Tell each turn the permissions on and those its message allows | T-4126 | Same files, and it gives its note the way T-4126 settled. |
| 4 | T-4128 Show the built fix against claude-code | T-4127 | Shows what T-4126 and T-4127 built. |
| 4 | T-4129 ADR refining ADR-0373, strategic-agents.md, flai.md | T-4127 | Records what was built. No path shared with T-4128. |

## Assumptions

- Only claude-code runs the assistant. The container and opencode adapters refuse the role `assist`, so criterion 5's "difference written down" covers them.
- The `command` harness starts the operator's command with the role's environment but no message and no session. T-4129 writes that down rather than changing it.
- The trial, `scripts/assistant-resume-trial.sh`, is a manual script under `scripts/`, not a Go test. Each run is a paid claude-code call, so no tier runs it on its own.
- T-4128 prefers `flai assistant send`, which needs the `assistant` host action on and this project's HTTP MCP server running. Without them it runs claude-code with the arguments the built harness gives, and says so.
- A conversation from before the change has no recorded digest and counts as changed, so its next turn follows the current definition.
- The role file's three copies change only if the assistant must be told to trust flai's permissions note.

## Proposed, not drafted

- Refuse the `command` harness for the role `assist`, since its turns never receive the operator's message. It is outside this story's criteria; say if you want it added to T-4129 or made a story of its own.

Source: S-0975 § Notes › Planning.

### 2026-12-16T15:28:47Z orchestrator
**Approved.** The five tasks, their four layers, the 21 file touches, the 1h30m forecast, and the 100 USD a week fit S-0975. Each criterion has a task that meets it, and your assumptions stand.

**The `command` harness:** do not add its refusal to T-4129. Criterion 5 asks only that an adapter's difference is written down, and T-4129 does that. D-0755 records the gap: the harness does not refuse the role `assist`, and a turn on it ends as a failed turn. Cite it in T-4129. Refusing the harness would be a story of its own, which is the operator's to create.

**For T-4126:** T-4125 may find that only a new session follows the current definition. The operator's earlier messages and the assistant's replies then go to that session marked as flai's addition, apart from the new message, as ADR-0373 § 1 needs.

Source: design/digest/D-0755-the-command-harness-does-not-refuse-role-assist-so-an-assistant-turn-on-it.md

### 2026-12-16T15:29:05Z orchestrator
Resolved: Plan approved; the command harness's refusal stays out of S-0975, and T-4129 writes the difference down.
