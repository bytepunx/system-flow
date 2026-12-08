---
id: I-0450
title: "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names"
class: impression
status: closed
count: 1
cost: 10m
first_reported: 2026-12-08T07:41:49Z
last_reported: 2026-12-08T07:41:49Z
updated: 2026-12-08T10:57:43Z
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
Closed 2026-12-08T10:57:43Z: S-0894 (T-3782, f61b91bd1): each project's launcher in flai serve reads the host configuration again at every look and, while a host-wide checks list is held and the checks action is on, keeps one thread by flai serve open on the project's system-flow.yaml, quoting the refusal and the move and clear commands, journalling the warning when it opens it (flai/internal/serve/checks_thread.go); it resolves the thread once the keys are gone or the action is off. checks_thread_test.go reproduces the missing thread. T-3783 says so in flai-cli.md, docs/operators/index.md, and runbooks/update.md.
