---
id: I-0601
title: A save or a shared path check on the dashboard's settings pages says nothing when the request does not reach the dashboard's server
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T11:56:38Z
last_reported: 2026-12-30T11:56:38Z
updated: 2027-01-02T08:59:48Z
---

# I-0601 A save or a shared path check on the dashboard's settings pages says nothing when the request does not reach the dashboard's server

## Description
A save or a shared path check on the dashboard's settings pages says nothing when the request does not reach the dashboard's server

## Instances

### 2026-12-30T11:56:38Z
Story: S-1084.
Read in the code while working S-1084, not seen by an operator. change() and checkShared() in flaiover/src/lib/components/SettingsPanel.svelte await the request with a finally and no catch. When the request itself fails, as when the dashboard has stopped, the button turns back on and the section shows neither saved nor an error. load() and loadSubprojects() in the same file do catch and say why. S-1084 only links the IDs in texts the panel already shows, so it leaves this as it is.

## Remediation

Story S-1186 remediates this issue, created from it at 2027-01-02T08:59:48Z.
