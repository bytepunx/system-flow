---
id: TH-1847
title: "Record an issue: flai stats ends a thread's wait at an entry by delegate that is not a decision"
anchor:
  path: design/system/metrics.md
status: open
participants: [orchestrator]
created: 2027-01-01T13:29:51Z
updated: 2027-01-01T13:29:51Z
---

# TH-1847 Record an issue: flai stats ends a thread's wait at an entry by delegate that is not a decision

On design/system/metrics.md.

## Entries

### 2027-01-01T13:29:51Z orchestrator
**Recommended: record one low-severity issue, and no story yet.** Say yes here, or say that the figure is fine as it is.

S-1136 lets the delegate answer threads in your place. Only an entry flai wrote as the delegate's decision counts as an answer. An entry that merely carries the author name `delegate` does not: the thread still awaits you, and no agent is started.

`flai stats` does not make that difference. It measures how long an agent waited on a thread, and it stops the clock at the first entry by anyone else that is not a recommendation. An entry by `delegate` that is no decision would stop it too early, so the waiting time would read too short.

**How likely it is:** low. flai refuses the delegate a plain reply, so such an entry comes only from a hand edit or from a session outside flai's guard that takes that name. It changes a statistic and nothing else.

**Why S-1136 did not fix it:** its plan left the measure alone, because `design/system/metrics.md` changes only with an ADR. The verifier found the gap. It said criterion 3, that such an entry does not end the thread's wait, is not fully met if "wait" includes this statistic. I read "wait" as whom the thread awaits, as ADR-0433 section 5 does, and put S-1136 in the merge queue on that reading. If you read it the other way, reply on a thread on S-1136 while it is in review or the validating lane, which sends it back to its agent.

**The fix, if you want it:** skip such an entry in `threadWait` in `flai/internal/metrics/waiting.go`, add a test, and say so in the row "A thread's wait" of `design/system/metrics.md`, with an ADR.
