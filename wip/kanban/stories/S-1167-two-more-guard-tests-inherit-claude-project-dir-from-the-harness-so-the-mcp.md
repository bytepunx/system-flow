---
id: S-1167
type: story
nature: improvement
title: Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them
status: backlog
owner: alex
created: 2027-01-02T08:59:27Z
updated: 2027-01-02T08:59:27Z
transitions: []
tags: []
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:27Z
---
# S-1167 Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Goal

This story remediates [I-0633](../../../design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md), "Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0633 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0633 is closed with `flai issue close I-0633 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0633. time_lost_per_cycle 10m: 5m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2027-01-01T13:50:35Z, 0.8 days before this story; under one cycle counts as one).
