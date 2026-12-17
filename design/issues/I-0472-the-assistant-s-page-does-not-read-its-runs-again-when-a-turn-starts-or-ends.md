---
id: I-0472
title: The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped
class: defect
status: closed
count: 2
cost: 10m
first_reported: 2026-12-13T02:01:25Z
last_reported: 2026-12-14T06:11:56Z
updated: 2026-12-17T09:57:09Z
usage:
  strategic:
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
---

# I-0472 The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Description
The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Instances

### 2026-12-13T02:01:25Z
Story: S-0956.
S-0956 built /workflow/assistant, which reads /api/roles/assistant again on flai serve's `agent` events that concern the role (`concernsRole`), as the other role pages do. flai serve sends the agent event for an assistant turn with an empty story and no role name the dashboard maps (`agentAbout` in flai/internal/serve/serve.go; the event mapping in flaiover/src/lib/server/agent.ts), so the dashboard drops it. The page's Running now and Activity tab are read again only on opening or reloading the page. A fix maps an assistant turn's agent event to `assistant` in the hub, or has the page follow the assistant turn notices the dashboard receives.

### 2026-12-14T06:11:56Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959): confirmed in the code, with one site the issue does not name: the id flai serve sends is the role's verb, assist, and the page compares it with the role's name, assistant. No new instance.

## Impact
flai/internal/serve/agent_events.go line 40, read today: a run that is no story's, planner's, orchestrator's, analyzer's, or curator's returns run.Role as the event's id, which for an assistant turn is "assist" (the explorer read flai/internal/conventions/conventions.go line 46 and flai/internal/serve/assistant.go line 153). flaiover/src/lib/server/agent.ts lines 47 to 52 name only orchestrator, analyzer, and curator. The explorer read flaiover/src/lib/roles.ts line 171: concernsRole compares the event's id with role.name, "assistant" on the assistant's page, so naming "assist" in agent.ts alone would still not match.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0991 remediates this issue, created from it at 2026-12-17T08:26:34Z.
Closed 2026-12-17T09:57:09Z: S-0991: flai serve's agentAbout now names an assistant turn by role assist in its agent notification, and runConcerns names its inbox agent event assistant, type role, role assist; the dashboard's hub maps role assist to ASSISTANT, 'assistant', so concernsRole on the assistant's page matches it and the page reads its runs again when a turn starts or ends. Tests: role_test.go and agent_events_test.go rows for an assist run, and agent.test.ts's role assist case, which fails without the hub's mapping.
