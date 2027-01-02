---
id: S-1156
type: story
nature: remediation
title: flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032
status: backlog
owner: alex
created: 2027-01-02T08:59:14Z
updated: 2027-01-02T08:59:14Z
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
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:14Z
---
# S-1156 flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032

## Goal

This story remediates [I-0527](../../../design/issues/I-0527-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md), "flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0527 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0527 is closed with `flai issue close I-0527 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0527. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:05:27Z, 9.1 days before this story).
