---
id: I-0537
title: The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T16:41:33Z
last_reported: 2026-12-24T16:41:33Z
updated: 2027-01-02T08:59:37Z
---

# I-0537 The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard

## Description
The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard

## Instances

### 2026-12-24T16:41:33Z
When an assistant turn fails, flai writes a notice into the conversation such as "The turn failed: stopped by the operator at 2026-12-24T16:37:37Z. Its log is /home/alex/.flai/serve/agents/sf-assistant-c-20261224T163455Z-f827cd-20261224T163455Z.log." (conversation c-20261224T163455Z-f827cd). AssistantChat.svelte (flaiover/src/lib/components) renders flai's notices as plain markdown, so the path shows as text with no link. The dashboard runs in a container and cannot open a file under the host's ~/.flai/serve, so the operator could not read why the turn ended. The dashboard already has a log viewer (LogViewer, through GET /api/log and flai's log.read, whose hostapi/logs.go reads files under flai serve's state folder), but the chat does not use it. The log itself is also raw stream-json, which an operator cannot read even when they find the file. Expected: the notice carries a link or button that opens the turn's log in the dashboard's log viewer, or the conversation's agent page, and states the reason the turn ended in words, so the operator never needs the host path or a shell.

## Remediation

Story S-1176 remediates this issue, created from it at 2027-01-02T08:59:37Z.
