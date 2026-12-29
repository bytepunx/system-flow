---
id: I-0578
title: TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce fails when go test runs in a story agent's shell, and passes in flai test
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-29T18:23:20Z
last_reported: 2026-12-29T18:23:20Z
updated: 2026-12-29T19:30:16Z
---

# I-0578 TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce fails when go test runs in a story agent's shell, and passes in flai test

## Description
TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce fails when go test runs in a story agent's shell, and passes in flai test

## Instances

### 2026-12-29T18:23:20Z
Story: S-1079.
go test on flai/internal/serve, run by hand in the shell of a story's agent that flai serve started, failed at agents_restart_test.go:470 on every run: with main's sources (go test -overlay) and with S-1079's alike, and again with FLAI_CONFIG unset. The same test passed inside flai test's go-test tier. So S-1079's change is not the cause. The likely cause, not proven, is another FLAI_* variable that flai serve sets for the session and the test does not clear: flai guard refuses to unset FLAI_AGENT and FLAI_SESSION, so it was not tried. Use flai test for this package until the test sets its own environment.

## Remediation
Closed 2026-12-29T19:30:16Z: A duplicate of I-0577, which records the same test failing at the same line in close-outs' integration tiers too. So the cause this issue calls likely, the environment of a story agent's shell, does not explain it. The occurrence is recorded on I-0577.
