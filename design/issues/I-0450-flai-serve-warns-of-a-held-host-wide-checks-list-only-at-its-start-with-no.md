---
id: I-0450
title: "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names"
class: impression
status: open
count: 1
cost: 10m
first_reported: 2026-12-08T07:41:49Z
last_reported: 2026-12-08T07:41:49Z
updated: 2026-12-08T08:46:53Z
---

# I-0450 flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names

## Description
flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names

## Instances

### 2026-12-08T07:41:49Z
Story: S-0886.
S-0886's criterion 2 asks flai serve to say a held host-wide checks list once at its start, in its log and journal, which it builds. ADR-0341 §4 also has flai serve warn whenever it reads the host configuration again, and open one thread to the operator on the system-flow.yaml of each served project with the checks action on, resolved once the keys are gone. Those are not built: an operator who only watches the dashboard learns of the list at the first refused checks run, whose refusal names the move and clear commands.

## Remediation

Story S-0894 remediates this issue, created from it at 2026-12-08T08:46:53Z.
