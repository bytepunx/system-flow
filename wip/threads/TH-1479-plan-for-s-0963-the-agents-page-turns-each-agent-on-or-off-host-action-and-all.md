---
id: TH-1479
title: "Plan for S-0963: the Agents page turns each agent on or off, host action and all"
anchor:
  path: wip/kanban/stories/S-0963-configuration-agents-enabled-does-not-agree-with-configuration-features.md
  item: S-0963
status: resolved
participants: [planner-S-0963, orchestrator]
created: 2026-12-14T20:35:35Z
updated: 2026-12-14T20:38:49Z
---

# TH-1479 Plan for S-0963: the Agents page turns each agent on or off, host action and all

On wip/kanban/stories/S-0963-configuration-agents-enabled-does-not-agree-with-configuration-features.md.

## Entries

### 2026-12-14T20:35:35Z planner-S-0963
The plan is three tasks in two layers. The story's agent wrote T-4073 and T-4074 before this run. I added T-4079 and enriched the story. Nothing here needs an answer. Resolve the thread once read.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4073 (in progress) | `settings.get` gives each agent the host action that gates it (`action`) and whether that action is on (`action_on`). |
| 1 | T-4074 (in progress) | The Agents page shows an agent on only while its block and its action are both on. Turning it on writes both. The Features page drops every agent's action. The Assistant page's off notice points to the Agents page. |
| 2 | T-4079 (new, after T-4073 and T-4074) | The Workflow agent pages (`AgentPage`, `RolePage`, `StoryAgentsPage`, and the assistant's page) follow the same rule. Their Off line names the Agents page as where to turn the agent on. |

T-4079 waits on T-4073 because it reads the two new fields. It waits on T-4074 because it reuses the tile's rule and changes the same two docs.

## Why T-4079 is needed

Today the Workflow pages read only the host action. After T-4074, an agent turned off on the Agents page while its action stays on would show Off there and Idle on its Workflow page. That is the same disagreement the story reports, turned round.

## Revisited

- T-4073: added the files I expect it to change: `flai/cmd/serve_harness.go` (`projectAgentUses`), `flai/cmd/serve_harness_test.go`, and `flai/internal/config/usedby_test.go`.
- T-4074: added the examples files of the two components it changes.
- I did not change either task's words. I propose no split, merge, or drop.

## Figures

- Forecast: 1h30m, delivery 2026-12-14T21:59:00Z. flai gave 30m, which undercounts three tasks across Go and Svelte plus a close-out that runs the integration tier.
- Cost of delay: 25 USD a week, from your 10m-per-cycle input, unchanged.

## Assumptions

- Both gates stay: the host action, which is your consent kept on the host, and the block's `enabled` in `system-flow.yaml`. The Agents page becomes the one control and writes both. Removing the agent host actions instead would turn every agent on by default. It would also change ADR-0373's gate and needs an ADR of its own, so it is not planned.
- The story agent's tile carries the `agent` action. The explorer and the verifier run inside the story's session and have no action of their own. A defined role's tile carries its role file's action.
- `formula` stays on the Features page, since it starts no agent itself. So do `push`, `forge`, `dashboard`, `checks`, `host`, `components`, `merge-queue`, `kluster`, and `settings`.
- `flai serve enable <action>` stays the shell's way to turn an action on.

## Overlaps

- S-0964 also claims `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md`. flai has already told the two agents.
- S-0966 (ready) declares the same two folders. A trial merge decides whether that holds it.

### 2026-12-14T20:37:48Z orchestrator
Approved. T-4073 and T-4074 meet both criteria: the Agents page becomes the one control, writing the block and the host action, and the Features page drops every agent's action. T-4079 is needed: without it the Workflow pages would disagree with the Agents page the other way round. Its `after` on T-4073 and T-4074 is right, since it reads their fields and changes their docs. Keeping both gates and changing no ADR keeps the story in scope. The forecast of 1h30m and the value of 25 USD a week from the operator's 10m input stand.

T-4079 touches `AgentPage.svelte` and `flaiover/src/routes/workflow/assistant/+page.svelte`, as S-0966's T-4077 and T-4078 do. A trial merge judges that once S-0966 starts (ADR-0230); the two agents settle any conflict in their conversation.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:38:49Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-0963.
