---
id: S-1174
type: story
nature: improvement
title: A role's harness definition is written again only in a shell, with flai role definition
status: backlog
owner: alex
created: 2027-01-02T08:59:35Z
updated: 2027-01-02T12:37:32Z
transitions: []
tags: [cli, template]
topics: [orchestration, harness]
touches: [flai/internal/roles/write.go, flai/internal/roles/write_test.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/serve/roledefinitions.go, flai/internal/serve/roledefinitions_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, design/adrs/README.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:35Z
---
# S-1174 A role's harness definition is written again only in a shell, with flai role definition

## Goal

This story remediates [I-0534](../../../design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md), "A role's harness definition is written again only in a shell, with flai role definition". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0534 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0534 is closed with `flai issue close I-0534 --reason` saying what fixed it

## Tasks
- T-5071 The roles package writes a role's generated definition into .flai-cache/agents, and flai role definition --write uses it

## Notes

Cost of delay inputs set by flai from I-0534. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:38Z, 8.7 days before this story).
