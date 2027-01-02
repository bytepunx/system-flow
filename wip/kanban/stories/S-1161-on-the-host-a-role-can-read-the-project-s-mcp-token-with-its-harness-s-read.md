---
id: S-1161
type: story
nature: remediation
title: On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged
status: backlog
owner: alex
created: 2027-01-02T08:59:20Z
updated: 2027-01-02T08:59:20Z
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
    at: 2027-01-02T08:59:20Z
---
# S-1161 On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged

## Goal

This story remediates [I-0590](../../../design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md), "On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0590 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0590 is closed with `flai issue close I-0590 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0590. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T06:40:19Z, 3.1 days before this story; under one cycle counts as one).
