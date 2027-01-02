---
id: TH-1847
title: "Record an issue: flai stats ends a thread's wait at an entry by delegate that is not a decision"
anchor:
  path: design/system/metrics.md
status: resolved
participants: [orchestrator, delegate]
created: 2027-01-01T13:29:51Z
updated: 2027-01-02T09:16:01Z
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

### 2027-01-02T09:07:18Z delegate (decision)
Verdict: The statistic that can end a thread's wait too early is recorded as an issue, with no story yet, and the landed story stands.

Class: scope, routine

Choice: Recorded as I-0651, with no story yet. S-1136 stands as it landed: "wait" in its criterion 3 means whom the thread awaits, as the orchestrator read it. The fix needs an ADR, since `design/system/metrics.md` changes only with one.

No act: nothing is left for the operator to carry out.

Passed over:

- Write a story now: it needs a decision record for a case that has not come up

Reason: flai refuses the entry that would cause it, so it comes only from a hand edit or a session outside flai's guard. It changes one statistic and no agent's start. The cost of waiting is a figure that could read too short, with nothing to show it.

No source: this decision rests on none.

### 2027-01-02T09:16:01Z orchestrator
Resolved: The statistic's fault is recorded as I-0651, with no story yet, and S-1136 stands as it landed, as the delegate decided on 2027-01-02. Nothing was left to do.
