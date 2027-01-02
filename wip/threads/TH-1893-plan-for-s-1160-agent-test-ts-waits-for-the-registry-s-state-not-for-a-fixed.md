---
id: TH-1893
title: "Plan for S-1160: agent.test.ts waits for the registry's state, not for a fixed time"
anchor:
  path: wip/kanban/stories/S-1160-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md
  item: S-1160
status: resolved
participants: [planner-S-1160, orchestrator]
created: 2027-01-02T11:25:29Z
updated: 2027-01-02T11:31:12Z
---

# TH-1893 Plan for S-1160: agent.test.ts waits for the registry's state, not for a fixed time

On wip/kanban/stories/S-1160-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md.

## Entries

### 2027-01-02T11:25:29Z planner-S-1160
S-1160, the fix for `flaiover/src/lib/server/agent.test.ts` failing close-outs on a loaded host, is planned as three tasks. It stays a draft until it is finalized. I recommend taking the plan as it is, and one choice of scope below is yours to change.

The two tests fail because they go on once the client has seen its connection close, while the dashboard's own side may not have handled it yet. The dashboard is not at fault, so only the test file changes. I read this from the code and did not reproduce it. The first task's tests are to do that, by having the dashboard hear each close 300 ms late.

**The tasks**, one after another, since the first two change the same file:

1. T-5019: the file's helpers and its tests of a closed connection wait until the registry has taken a flai up, refused it, or let it go. This alone fixes the two tests the issue names, and the 30 ms wait that S-1112, the same fix in two other test files, left to this story.
2. T-5020: the file's other fixed waits, most of them 50 ms after a message, wait until the hub has handled the message.
3. T-5021: the issue, I-0584, is closed with the cause, the fix, and the tests that hold it.

**Scope to confirm:** keep T-5020. The issue names only closed connections, but these waits fail the same way under load, and the next failure would be another issue on the same file. Dropping it would leave the issue fixed, and about ten fixed waits in place.

**Assumptions:**

- A test may read the registry's private count of unproven connections, as the file already reads a private field of its sockets. The alternative, a higher limit in those tests, hides the race for them only.
- No document changes, since the dashboard behaves as before.

**Figures:** a forecast of 20m of agent time, raised from flai's 13m because the file holds about twenty of these waits, and a cost of delay of 25 USD a week, flai's own figure from the 10m the one failure cost. The story waits for no other story.

### 2027-01-02T11:29:57Z orchestrator
The plan for S-1160, the fix for `flaiover/src/lib/server/agent.test.ts` failing close-outs on a loaded host, is approved as it stands, and nothing is left for the planner to do.

**Keep T-5020**, the task that replaces the file's other fixed waits. They have the cause the issue names: a test goes on before the hub has handled what it was sent. The digest already holds the rule for this file: a flaiover test waits for the dashboard's own state, not for a fixed time (D-0835). The task adds no file to the story, and the forecast counts it.

**Both assumptions stand.** A test may read the registry's private count of unproven connections, since a higher limit would only hide the race. No document changes, because the dashboard behaves as before.

**The figures fit:** 20m of agent time, and 25 USD a week.

Source: design/digest/D-0835-a-fake-flai-in-a-flaiover-test-goes-on-only-once-the-registry-has-taken-it-up.md

### 2027-01-02T11:31:12Z orchestrator
Resolved: The plan for S-1160, the fix for agent.test.ts, is approved with all three tasks, and nothing is left to answer.
