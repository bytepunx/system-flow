---
id: S-1105
type: story
nature: remediation
title: The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal
status: backlog
owner: alex
created: 2026-12-30T15:04:50Z
updated: 2026-12-30T15:04:50Z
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
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:50Z
---
# S-1105 The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Goal

This story remediates [I-0572](../../../design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md), "The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0572 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0572 is closed with `flai issue close I-0572 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0572. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T03:07:37Z, 1.5 days before this story; under one cycle counts as one).
