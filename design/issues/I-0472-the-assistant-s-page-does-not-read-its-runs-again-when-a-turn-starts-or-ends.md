---
id: I-0472
title: The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-13T02:01:25Z
last_reported: 2026-12-13T02:01:25Z
updated: 2026-12-13T02:01:25Z
---

# I-0472 The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Description
The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Instances

### 2026-12-13T02:01:25Z
Story: S-0956.
S-0956 built /workflow/assistant, which reads /api/roles/assistant again on flai serve's `agent` events that concern the role (`concernsRole`), as the other role pages do. flai serve sends the agent event for an assistant turn with an empty story and no role name the dashboard maps (`agentAbout` in flai/internal/serve/serve.go; the event mapping in flaiover/src/lib/server/agent.ts), so the dashboard drops it. The page's Running now and Activity tab are read again only on opening or reloading the page. A fix maps an assistant turn's agent event to `assistant` in the hub, or has the page follow the assistant turn notices the dashboard receives.

## Remediation
