---
id: I-0577
title: "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back"
class: defect
status: closed
count: 4
cost: 29m
first_reported: 2026-12-29T17:47:40Z
last_reported: 2026-12-29T20:24:36Z
updated: 2026-12-30T12:54:32Z
---

# I-0577 TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Description
TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Instances

### 2026-12-29T17:47:40Z
Story: S-1065.
S-1065's close-out at 2026-12-29T17:25Z (job S-1065-20261229T172447Z) stopped at tier integration after 21m38s, failing flai/internal/serve/agents_restart_test.go:411: "a second look started the agent again for the same send back". The run it shows ended at 17:43:32Z with Outcome failed, "ended (exit 0) with S-0001 in in-progress", and SentBack TH-0001. S-1065 changes nothing under flai/internal/serve. The test came with S-1063 (7556abac1), whose own close-out and the release of 1.136.14 passed, so the test passes some runs and fails others; it looks like a race between the stub agent's end and the second look. The close-out was asked for again.

### 2026-12-29T18:42:40Z
Story: S-1065.
The verify at S-1065's head 16c331e (18:06Z, after its move to review) stopped at tier integration after 15m. The failing test was the sibling TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce, at flai/internal/serve/agents_restart_test.go:470, with the same message: "a second look started the agent again for the same send back". The run it shows started and ended at 18:18:05Z, with Outcome failed, "ended (exit 0) with S-0001 in in-progress", and SentBack TH-0001. The operator sent S-1065 back from review on TH-1719 ("tests must pass before being approved"). S-1065 changes nothing under flai/internal/serve. Its close-outs were 2 failed out of 3 runs, at the same commit content: f17cad8 passed, and 2751736 and 16c331e failed. A guess at the cause, not yet checked: the run that a send back starts can start in the same second as the send back. startedBefore truncates to the second, so replySentBacks then drops the story, and another start path takes it up on the next look. The test and the code are S-1063's and S-1061's, and S-1067, S-1073, and S-1075 claim agents_restart_test.go.

### 2026-12-29T19:30:15Z
Story: S-1079.
TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce failed at agents_restart_test.go:470 on each run by hand of go test on flai/internal/serve in S-1079's worktree, with main's sources (go test -overlay) and with S-1079's alike, and once more run alone. It passed in S-1079's flai test and in both of its close-outs' integration tiers, at 01a64bdb8 and 3cb6936d8. S-1079 does not change the code it tests. First recorded as I-0578, now closed as a duplicate of this issue.

### 2026-12-29T20:24:36Z
Story: S-1070.
S-1070's close-out (job S-1070-20261229T194249Z, round 2, head b0fee9172) stopped at tier integration after 18m48s on TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce, agents_restart_test.go:470. Repeated eight times alone there, it and its sibling failed. Cause: replyOnFinding dates the operator's reply one second ahead, so a stub run that ends within that second is older than the reply and is started again. S-1070 takes the fix S-1071 and S-1078 carry, which waits out that second; both tests then pass eight times of eight.

## Remediation

Story S-1093 remediates this issue, created from it at 2026-12-30T12:32:57Z.
Closed 2026-12-30T12:54:32Z: fixed by d66f48bfc, on main since S-1075. The cause was in the tests, not in flai: their helper `replyOnFinding` dated the operator's reply one second ahead, so a stub run that ended within that second was older than the reply and was rightly started again. The helper now returns only once the reply's time has come. S-1093 checked it on 2026-12-30 with 15 repeats of each of the two tests: without the wait 27 of 30 runs failed with this message, with it 30 of 30 passed, and 30 of 30 again with GOMAXPROCS=1.
