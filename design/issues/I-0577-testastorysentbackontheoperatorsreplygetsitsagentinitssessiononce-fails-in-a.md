---
id: I-0577
title: "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back"
class: defect
status: open
count: 1
cost: 25m
first_reported: 2026-12-29T17:47:40Z
last_reported: 2026-12-29T17:47:40Z
updated: 2026-12-29T17:47:40Z
---

# I-0577 TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Description
TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Instances

### 2026-12-29T17:47:40Z
Story: S-1065.
S-1065's close-out at 2026-12-29T17:25Z (job S-1065-20261229T172447Z) stopped at tier integration after 21m38s, failing flai/internal/serve/agents_restart_test.go:411: "a second look started the agent again for the same send back". The run it shows ended at 17:43:32Z with Outcome failed, "ended (exit 0) with S-0001 in in-progress", and SentBack TH-0001. S-1065 changes nothing under flai/internal/serve. The test came with S-1063 (7556abac1), whose own close-out and the release of 1.136.14 passed, so the test passes some runs and fails others; it looks like a race between the stub agent's end and the second look. The close-out was asked for again.

## Remediation
