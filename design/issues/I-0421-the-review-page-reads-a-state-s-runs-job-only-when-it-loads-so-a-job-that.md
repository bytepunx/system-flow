---
id: I-0421
title: The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload
class: impression
status: open
count: 1
cost: 5m
first_reported: 2026-11-28T01:47:30Z
last_reported: 2026-11-28T01:47:30Z
updated: 2026-12-09T00:06:19Z
---

# I-0421 The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload

## Description
The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload

## Instances

### 2026-11-28T01:47:30Z
Story: S-0814.
S-0814 made the review page follow a job a state's runs: starts (T-3485). The page reads resolve.status in load(), which runs when the page opens or the story changes. S-0804's Rebase and resolve stream reads it the same way. A Rebase and resolve is started from the page, so the page follows it from the start. A state job is started by flai serve when a story enters the state. An operator who has the story's review page open when the story enters such a state sees nothing until they reload. The page could re-read resolve.status on the live-events socket's change to the story. That was not measured, and it is outside S-0814's criteria.

## Remediation

Story S-0910 remediates this issue, created from it at 2026-12-09T00:06:19Z.
