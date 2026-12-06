---
id: D-0706
title: A field added to hostapi.RoleState, agent.status's role entry, has no omitempty, joins the field list TestTheDashboardReadsTheRoleEntryFlaiAnswers wants, and is typed in flaiover's roles.ts RoleState
kind: decision
sources: [S-0874, T-3720]
topics: [flai, flaiover, dashboard]
paths: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/contract_test.go, flaiover/src/lib/roles.ts, flai/internal/roles/roles.go]
date: 2026-12-05
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0706 A field added to hostapi.RoleState, agent.status's role entry, has no omitempty, joins the field list TestTheDashboardReadsTheRoleEntryFlaiAnswers wants, and is typed in flaiover's roles.ts RoleState

S-0874 added a role's `indicator` to agent.status's role entry ([ADR-0340](../adrs/0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md)), in T-3720. Its narrative, `wip/archive/agents/S-0874.md`, records under Decisions:

> hostapi.RoleState's indicator is json indicator (no omitempty), null when the file names none: contract_test requires every role-state field in the JSON. roles.Role keeps omitempty. flaiover types it optional, as its panels build entries without it.

The test is `TestTheDashboardReadsTheRoleEntryFlaiAnswers` in `flai/internal/hostapi/contract_test.go` (S-0420). It marshals an empty `RoleState` and fails on any field left out of the JSON ("the dashboard reads every field"). It also holds the fields, in order, to a fixed list, and checks them against `RoleState` in `flaiover/src/lib/roles.ts`.

So a later field on a role's entry is tagged without `omitempty` on `hostapi.RoleState` and answers null when empty. It is added to the test's `want` list in its place and to flaiover's `RoleState`, optional there when the dashboard's panels build entries without it. The role file's own struct, `roles.Role` in `flai/internal/roles/roles.go`, keeps `omitempty`.

Sources: S-0874 (`wip/archive/agents/S-0874.md`, Decisions), T-3720.
