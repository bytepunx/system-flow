---
id: I-0577
title: "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back"
class: defect
status: open
count: 2
cost: 43m
first_reported: 2026-12-29T17:47:40Z
last_reported: 2026-12-29T18:42:40Z
updated: 2026-12-29T18:42:40Z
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

## Remediation
