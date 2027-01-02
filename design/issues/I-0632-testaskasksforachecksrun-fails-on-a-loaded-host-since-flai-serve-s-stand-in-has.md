---
id: I-0632
title: TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request
class: defect
status: open
count: 1
cost: 12m
first_reported: 2027-01-01T12:34:08Z
last_reported: 2027-01-01T12:34:08Z
updated: 2027-01-02T08:59:10Z
---

# I-0632 TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request

## Description
TestAskAsksForAChecksRun fails on a loaded host, since flai serve's stand-in has 50ms to take the request

## Instances

### 2027-01-01T12:34:08Z
Story: S-1136.
In flai test race of S-1136, run beside the integration suite (load average above 15), flai/internal/kluster/request_test.go:102 failed: the quick wait gives Take 50ms, and the goroutine that stands in for flai serve was not scheduled in time. The package is untouched by the story and its tests pass on a quieter host. A longer Take in quick for the tests that expect an answer would end it.

## Remediation

Story S-1152 remediates this issue, created from it at 2027-01-02T08:59:10Z.
