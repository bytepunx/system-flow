---
id: I-0468
title: flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it
class: defect
status: closed
count: 1
cost: 2m
first_reported: 2026-12-11T08:28:51Z
last_reported: 2026-12-11T08:28:51Z
updated: 2026-12-17T14:19:42Z
---

# I-0468 flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it

## Description
flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it

## Instances

### 2026-12-11T08:28:51Z
Story: S-0939.
Found beside I-0465, which is about flai manifest set and flai components config. Run with this branch's flai on a scratch manifest with an agent block in the middle: flai agent set --model, given the model it already had, exited 0, moved agent: to the end of system-flow.yaml, and deleted the comment on its line, the one after its model, and the comment line above the next key, planning. From reading, WriteAgent in flai/internal/manifest/agent.go drops every line from agent: to the next top-level key, top-level comments among them, and appends AgentBlock at the end. mapLines in flai/internal/manifest/settings_list.go, which S-0939 wrote, with setKey, would keep the place and the comments.

## Remediation

Story S-0994 remediates this issue, created from it at 2026-12-17T08:26:37Z.
Closed 2026-12-17T14:19:42Z: S-0994: WriteAgent writes the agent block through setKey and mapLines where it stands, and removes it with removeKey, so flai agent set and clear keep its place, its comments, and those of the key after it; TestWriteAgentKeepsTheBlocksPlaceAndComments and TestFlaiAgentSetKeepsAMidFileBlockInPlace reproduce the instance.
