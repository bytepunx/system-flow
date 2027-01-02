---
id: S-1169
type: story
nature: improvement
title: "A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider"
status: backlog
owner: alex
created: 2027-01-02T08:59:29Z
updated: 2027-01-02T08:59:29Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:29Z
---
# S-1169 A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider

## Goal

This story remediates [I-0522](../../../design/issues/I-0522-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md), "A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0522 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0522 is closed with `flai issue close I-0522 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0522. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-12-23T20:51:03Z, 9.5 days before this story).
