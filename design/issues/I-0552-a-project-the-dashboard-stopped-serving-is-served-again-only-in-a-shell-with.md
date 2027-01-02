---
id: I-0552
title: A project the dashboard stopped serving is served again only in a shell, with flai serve project add
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-25T08:17:23Z
last_reported: 2026-12-25T08:17:23Z
updated: 2027-01-02T08:59:38Z
---

# I-0552 A project the dashboard stopped serving is served again only in a shell, with flai serve project add

## Description
A project the dashboard stopped serving is served again only in a shell, with flai serve project add

## Instances

### 2026-12-25T08:17:23Z
Story: S-1047.
S-1047's flaiover guard found it: SettingsPanel.svelte tells the operator, after Stop serving, to serve the project again with `flai serve project add <root>` on the host. No host API method or action adds a served project (inventory row C44).

## Remediation

Story S-1177 remediates this issue, created from it at 2027-01-02T08:59:38Z.
