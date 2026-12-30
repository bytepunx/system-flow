---
id: T-4648
type: task
nature: remediation
title: flai serve starts the planner for a reply written during its run that the run ended without reading
status: done
parent: S-1081
owner: alex
created: 2026-12-29T22:00:45Z
updated: 2026-12-30T04:51:47Z
transitions:
  - to: ready
    at: 2026-12-30T04:51:25Z
    by: agent-S-1081
  - to: in-progress
    at: 2026-12-30T04:51:25Z
    by: agent-S-1081
  - to: done
    at: 2026-12-30T04:51:47Z
    by: agent-S-1081
stream: S-1081
tags: [cli]
touches: [flai/internal/serve/replan.go, flai/internal/serve/planner_triggers_test.go]
after: [T-4647]
usage:
  source: log
  seconds: 22
  estimated: true
  priced_by: estimate
  models: []
---
# T-4648 flai serve starts the planner for a reply written during its run that the run ended without reading

## Work

`planReplyAwaits` in `flai/internal/serve/replan.go` takes a planner run that ended at or after a reply as that reply's record. Have it ask T-4647's rule instead: a run is the record only when it had read the reply. Keep the rest:

- A run under way on the item or on its epic holds the reply back, and so does one not settled.
- A failed run holds it back for `planRetry`, and the newest run that did not fail is then the record. Judge that run by whether it had read the reply too, with its own start and end, since the failed run's look has moved the agent's cursor.
- `orchestration.coalesce`, the open thread, and the `plan` action gate the start as before.

Two tests in `planner_triggers_test.go` assert today's rule. Change them to the new one, and say so in the commit:

- `TestAReplyWhileAPlannerRunsStartsNoSecondRun`. Write its reply a second or more after the run started, or it fails at random: a reply in the second the run started counts as read.
- `TestAReplyAwaitsAPlannerRunUntilOneEndsAfterIt`, the case "a run ended in its second", which now awaits a run. The case "a run ended after it" does not change, since that run starts in the reply's second.

It waits for T-4647, whose rule it calls.

## Done when

- A test writes a reply while the planner runs, ends the run with no look since, and sees one new run with the trigger `reply TH-nnnn`. The look after that run starts nothing more.
- With a look during the run after the reply, nothing starts.
- A test covers a reply lost to a failed run: a planner run ends well, a reply is written after it, and the planner started for it looks at its inbox and fails. Nothing starts within `planRetry`, and the planner starts once it has passed.
- The other failure cases are covered: no cursor and a damaged one start the planner once, a failed run holds the reply back until `planRetry` has passed, a thread resolved before the run ended starts nothing, and with `plan` off nothing starts and the log says why once.
- `scripts/flai-test.sh` passes for `internal/serve`.

## Notes
