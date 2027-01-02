---
id: S-1163
type: story
nature: remediation
title: Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger
status: backlog
owner: alex
created: 2027-01-02T08:59:22Z
updated: 2027-01-02T08:59:22Z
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
    at: 2027-01-02T08:59:22Z
---
# S-1163 Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger

## Goal

This story remediates [I-0595](../../../design/issues/I-0595-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md), "Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0595 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0595 is closed with `flai issue close I-0595 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0595. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T07:56:07Z, 3 days before this story; under one cycle counts as one).
