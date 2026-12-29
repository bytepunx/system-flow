---
id: I-0576
title: Two tests of an agent started on the operator's reply fail on main, since the test dates the reply after the stub's run ends
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-29T13:40:50Z
last_reported: 2026-12-29T13:40:50Z
updated: 2026-12-29T13:40:54Z
---

# I-0576 Two tests of an agent started on the operator's reply fail on main, since the test dates the reply after the stub's run ends

## Description
Two tests of an agent started on the operator's reply fail on main, since the test dates the reply after the stub's run ends

## Instances

### 2026-12-29T13:40:50Z
Story: S-1071.
TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce and TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce failed in 11 of 12 runs on main at a0bf8590d, with "a second look started the agent again for the same send back". replyOnFinding dates the operator's reply one second ahead, so that it comes after the move to review. S-1063's startOnReplies starts an agent on a reply dated after its run ended, and the stub's run ends within that second, so the second look starts it again. flai itself is right: a reply in use is not dated ahead. Any story's close-out that runs the serve tests stops here. S-1071 has the helper wait until the reply's time has come (flai/internal/serve/agents_restart_test.go).

## Remediation
Closed 2026-12-29T13:40:54Z: Fixed by S-1071: replyOnFinding returns once the reply's time has come, so the stub's run starts after the reply, as an agent's does in use. The reply tests passed 15 of 15 repeats, and the whole serve package passed.
