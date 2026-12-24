---
id: I-0538
title: "flai check finds `narrative.state` outside the story at close-out"
class: efficiency
status: open
count: 1
first_reported: 2026-12-24T17:52:43Z
last_reported: 2026-12-24T17:52:43Z
updated: 2026-12-24T17:52:43Z
---

# I-0538 flai check finds `narrative.state` outside the story at close-out

## Description
flai check finds `narrative.state` outside the story at close-out

## Instances

### 2026-12-24T17:52:43Z
Story: S-1034.
flai check found outside the story:
`wip/agents/S-1029.md`: S-1029's narrative's ## Next steps is not a list; write them as one, the very next action first, with flai stream state S-1029 --next, or the MCP tool stream_state

## Remediation
