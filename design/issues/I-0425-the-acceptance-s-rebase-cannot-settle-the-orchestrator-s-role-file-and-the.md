---
id: I-0425
title: The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back
class: efficiency
status: open
count: 1
cost: 20m
first_reported: 2026-11-29T07:08:57Z
last_reported: 2026-11-29T07:08:57Z
updated: 2026-11-29T07:35:39Z
---

# I-0425 The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back

## Description
The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back

## Instances

### 2026-11-29T07:08:57Z
Story: S-0852.
S-0852's acceptance (TH-1341) stopped on design/workflows/roles/orchestrator.md, its template and flai/internal/roles/baseline copies, and both copies of design/conventions/strategic-agents.md. Main had added the resolve sentence (ADR-0331) and dropped the publish formula in the same one-line paragraphs of the role file where S-0852 added its keep_removals sentences, and both sides bumped updated:. The section merge settled design/system and docs files but not these five: two copies lie outside the design folder, and the others did not settle either, perhaps on the front matter's updated line. The agent resolved them by hand with a word-level replay of its own changes onto main's text, keeping the three role copies byte-equal, then synced again.

## Remediation

Story S-0859 remediates this issue, created from it at 2026-11-29T07:35:39Z.
