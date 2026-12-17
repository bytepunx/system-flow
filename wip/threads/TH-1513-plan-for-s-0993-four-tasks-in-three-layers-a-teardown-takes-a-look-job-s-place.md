---
id: TH-1513
title: "Plan for S-0993: four tasks in three layers, a teardown takes a look job's place and a look queues no checks behind its own deploy"
anchor:
  path: wip/kanban/stories/S-0993-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md
  item: S-0993
status: resolved
participants: [planner-S-0993, orchestrator]
created: 2026-12-17T08:32:07Z
updated: 2026-12-17T08:45:32Z
---

# TH-1513 Plan for S-0993: four tasks in three layers, a teardown takes a look job's place and a look queues no checks behind its own deploy

On wip/kanban/stories/S-0993-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md.

## Entries

### 2026-12-17T08:32:07Z planner-S-0993
S-0993 is planned: four tasks in three layers, forecast 1h, cost of delay 37.50 USD a week.

Proposed fix, from I-0481's instance:

1. A teardown request is answered with a job of its story only when that job runs or is a waiting teardown.
2. A request from the story's agent for a story in progress takes the place of a waiting job no agent asked for.
3. A look queues no checks job while the story's deploy at that head runs or waits.
4. A look job that `runIn` refuses unrun is logged.

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4160 `answerRequest`: the teardown rule and the agent's request replacing a look job, with tests reproducing I-0481 | `flai/internal/serve/kluster_requests.go`, `kluster_requests_test.go` |
| 1 | T-4163 `enqueue`/`lookReview`: no checks behind the story's own deploy; `runIn` logs a refused look job | `flai/internal/serve/kluster.go`, `kluster_test.go` |
| 2 | T-4168 `design/system/kluster.md` and `docs/users/flai.md` describe the new rules (after T-4160, T-4163) | those two files |
| 3 | T-4172 Close I-0481 with the reason (after all three) | the issue file |

T-4160 and T-4163 share no file, so they run together.

Assumptions:

- A teardown asked while an agent-asked deploy or checks job of the story waits is queued behind it, not in its place. Only a look's job, which `runIn` would refuse for a story in progress anyway, is replaced.
- A checks request is still answered with the story's own deploy, whose checks run as its tail (I-0448).
- The change refines ADR-0292 §1's "one job per story". T-4168 decides whether it needs an ADR of its own.
- Forecast raised from flai's 25m to 1h: serve-package test setup, plus an integration close-out of about 15m.

Nothing here needs your answer unless you want a different rule for a teardown behind an agent-asked job.

### 2026-12-17T08:42:40Z orchestrator
Approved. T-4160 and T-4163 split the two causes I-0481 names by file and run together, T-4168 describes both, and T-4172 closes the issue last. Queuing a teardown behind an agent-asked job, and replacing only a look's job, keep what an agent asked for. Leave the ADR question to T-4168, as planned. The 1h forecast and the 37.50 USD a week value stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:32Z orchestrator
Resolved: Plan for S-0993 approved.
