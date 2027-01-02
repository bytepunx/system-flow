---
id: S-1182
type: story
nature: remediation
title: "TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it"
status: backlog
owner: alex
created: 2027-01-02T08:59:44Z
updated: 2027-01-02T08:59:44Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:44Z
---
# S-1182 TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it

## Goal

This story remediates [I-0580](../../../design/issues/I-0580-testalandingrefusedforthestorysownreasonreturnsittoreview-fails-under-load-the.md), "TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0580 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0580 is closed with `flai issue close I-0580 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0580. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T19:59:10Z, 3.5 days before this story; under one cycle counts as one).
