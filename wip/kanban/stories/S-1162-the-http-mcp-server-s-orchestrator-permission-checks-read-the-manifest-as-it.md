---
id: S-1162
type: story
nature: remediation
title: The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts
status: backlog
owner: alex
created: 2027-01-02T08:59:21Z
updated: 2027-01-02T08:59:21Z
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
    at: 2027-01-02T08:59:21Z
---
# S-1162 The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts

## Goal

This story remediates [I-0591](../../../design/issues/I-0591-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md), "The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0591 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0591 is closed with `flai issue close I-0591 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0591. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T06:40:22Z, 3.1 days before this story; under one cycle counts as one).
