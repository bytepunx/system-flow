---
id: I-0516
title: The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-22T03:22:56Z
last_reported: 2026-12-22T03:22:56Z
updated: 2027-01-02T09:00:23Z
---

# I-0516 The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell

## Description
The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell

## Instances

### 2026-12-22T03:22:56Z
Project: authstar.
The operator asked the assistant to clear the flai check --strict findings blocking a template upgrade's finish. The assistant cleared the others, but a cancelled story still needed archiving, and guard refused flai archive (also its --dry-run) because the assistant's role file lists no such call. The operator has to run flai archive <id> in a shell before finishing the upgrade.

## Remediation

Story S-1208 remediates this issue, created from it at 2027-01-02T09:00:23Z.
