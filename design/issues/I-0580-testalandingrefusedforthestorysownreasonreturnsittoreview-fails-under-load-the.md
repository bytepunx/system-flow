---
id: I-0580
title: "TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it"
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-29T19:59:10Z
last_reported: 2026-12-29T19:59:10Z
updated: 2027-01-02T08:59:44Z
---

# I-0580 TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it

## Description
TestALandingRefusedForTheStorysOwnReasonReturnsItToReview fails under load: the story is still in the lane when the test reads it

## Instances

### 2026-12-29T19:59:10Z
Story: S-1078.
In one of six whole runs of `scripts/integration.sh` at `-p 4`, with the host at a load of about 45, `flai/internal/serve/lane_land_test.go:210` failed with "S-0001 is validating, moved by flai; want it returned to review by flai". The other five runs passed it, and so did a run on one core. The cause is not found: the test reads the story straight after `inLaneWithJob` returns, so the return to review may not have been made yet. In the validating lane, whose `integration` suite runs at `-p 4` from S-1078 on, this failure sends a story back.

## Remediation

Story S-1182 remediates this issue, created from it at 2027-01-02T08:59:44Z.
