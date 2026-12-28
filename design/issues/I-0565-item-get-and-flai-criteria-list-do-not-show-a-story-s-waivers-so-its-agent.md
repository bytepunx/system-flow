---
id: I-0565
title: item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion
class: defect
status: open
count: 1
cost: 20m
first_reported: 2026-12-28T23:33:50Z
last_reported: 2026-12-28T23:33:50Z
updated: 2026-12-28T23:35:29Z
---

# I-0565 item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion

## Description
item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion

## Instances

### 2026-12-28T23:33:50Z
Story: S-1056.
The operator waived S-1056's criteria 2 and 3 at 2026-12-28T18:57Z, and the waivers are in the story's front matter (`waivers:`). S-1056's agent read the story with the MCP `item_get` and with `flai criteria list --json`. Neither shows `waivers`, so it judged that no waiver was recorded, and it would have asked a fourth time had the move to review not gone through. Only the change kind `edited` with `to: waivers` in the inbox hinted at it.

## Remediation

Return a story's `waivers` (each criterion, reason, by, and at) from the MCP `item_get` and `flai item show --json`. In `flai criteria list` and its `--json`, mark each waived criterion with its waiver. Have the story prompt say that a waived criterion needs no tick from its agent.

Story S-1074 remediates this issue, created from it at 2026-12-28T23:35:29Z.
