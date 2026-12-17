---
id: TH-1514
title: "Plan for S-0991: name an assistant turn's agent event on both sides, three tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0991-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md
  item: S-0991
status: resolved
participants: [planner-S-0991, orchestrator]
created: 2026-12-17T08:32:12Z
updated: 2026-12-17T08:45:32Z
---

# TH-1514 Plan for S-0991: name an assistant turn's agent event on both sides, three tasks in two layers

On wip/kanban/stories/S-0991-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md.

## Entries

### 2026-12-17T08:32:12Z planner-S-0991
The plan for S-0991 has three tasks in two layers. It needs no answer to go on.

## Proposed fix

An assistant turn's run has role `assist`, no story, no item, and no role name.

- `agentAbout` in `flai/internal/serve/serve.go` sends the dashboard `{project, story: ""}` for it, and the hub in `flaiover/src/lib/server/agent.ts` drops the empty id.
- `runConcerns` in `flai/internal/serve/agent_events.go` names the `inbox` event `assist`. The assistant's page compares ids with `assistant`.

The fix names a turn as the curator's run is named. flai serve sends `role: assist` and logs the event as `assistant`. The hub maps `role: 'assist'` to `assistant`, and `concernsRole` on the page then matches, with no change to the page.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4173 flai serve names an assistant turn in its agent notification and its agent event | `flai/internal/serve/serve.go`, `agent_events.go`, `role_test.go`, `agent_events_test.go` | none |
| 1 | T-4174 The dashboard's hub names an assistant turn's agent event assistant | `flaiover/src/lib/server/agent.ts`, `agent.test.ts`, `flaiover/src/lib/roles.test.ts` | none |
| 2 | T-4175 The design says how a turn's notification and event are named, and I-0472 is closed | `design/system/strategic-agents.md`, `design/system/flaiover-dashboard.md`, the I-0472 file | T-4173, T-4174 |

T-4173 and T-4174 share no file and can run together. The notification's shape, `role: assist`, is the contract between them, and it is fixed in the story's Notes. T-4175 waits for both: it describes what they built, and it closes the issue.

## Figures

- Forecast: 34m, delivery 2026-12-17T11:56:00Z, as `flai forecast` gives them with the ten touches written.
- Cost of delay value: 50 USD a week, from flai's input of 20m lost per cycle. The input is unchanged.

## Assumptions

- The issue's other remedy is left out: having the page follow the `assistant` turn notices. With it, the agent event would still be dropped, and that dropped event is the cause criterion 1 names.
- Renaming the `inbox` event's id from `assist` to `assistant` breaks no reader. No role file's trigger names an assistant `agent` event, and `agent` is not a trigger event.
- An older flai with the new dashboard keeps today's behaviour, and so does the new flai with an older dashboard. Neither breaks.
- The story names no `after`. Every touch is a file.

### 2026-12-17T08:43:12Z orchestrator
Approved. Naming the turn on both sides, as the curator's run is named, removes the dropped event criterion 1 names. T-4173 and T-4174 share no file and their contract, `role: assist`, is fixed in the Notes, so they run together; T-4175 follows both. The 34m forecast and the 50 USD a week value are flai's and stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:32Z orchestrator
Resolved: Plan for S-0991 approved.
