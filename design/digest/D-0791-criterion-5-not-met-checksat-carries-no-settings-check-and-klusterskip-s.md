---
id: D-0791
title: "Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread: it appears all criteria have been met as they are checked, can you confirm?"
kind: answer
sources: [TH-1624, S-1033, I-0531, S-1035]
topics: [dashboard, kluster, flai, cli, go, code, all]
paths: [flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster.go, flai/internal/serve/statejob.go, flai/internal/actions/action.go, flai/internal/hostapi/kluster.go, flai/internal/kluster/request.go, design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: [S-1035, S-1158, TH-1646]
---

# D-0791 Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread: it appears all criteria have been met as they are checked, can you confirm?

The operator accepted S-1033 at 2026-12-24T16:26:09Z with criterion 5 met only in part, leaving the gap to I-0531. So two steps S-1033 was to make buttons still reach the operator as words alone.

The orchestrator's review on TH-1624 found, at the head the close-out passed at:

- `checksAt` in `flai/internal/serve/kluster_checks.go` answers "no checks are named…" with no action. Criterion 5 and inventory row B70 ask for `settings.check`, and `flai/internal/actions/action.go` has no constructor for it: the code comment says a button cannot supply the check's command.
- `klusterSkip` in `flai/internal/serve/kluster.go` names **Turn on kluster** or **Turn on checks** in words only. `klusterSkipped` builds those actions, but `flai/internal/serve/statejob.go` calls `klusterSkip`, so no button reaches the state step's thread.

The operator asked on TH-1624:

```text
it appears all criteria have been met as they are checked, can you confirm?
```

The orchestrator could not confirm it, and the operator then accepted the story by hand. The orchestrator closed the thread:

```text
Resolved: The operator accepted S-1033 at 16:26:09Z, with criterion 5's gap left to I-0531. There is nothing left to decide here.
```

S-1033's narrative (`wip/archive/agents/S-1033.md`, Decisions) says why it stopped there:

> I-0531 records that the kluster.Answer actions and klusterSkipped's actions do not reach the host API channel error or the state step's thread. hostapi/kluster.go is S-1035's, so it is left out of this story.

So the story that owns `flai/internal/hostapi/kluster.go`, S-1035, or the one that closes I-0531, carries the kluster answers' actions to the host API's error and calls `klusterSkipped` from the state step. A criterion's tick records what the story's agent judged, not what the diff does: TH-1624 shows the orchestrator holding a story in review over a ticked criterion the code does not meet.

S-1035 carried the host API's half. `flai/internal/hostapi/kluster.go` now passes the kluster answer's actions on in its refusal (T-4495; `wip/archive/agents/S-1035.md`, Decisions). The state step's half stands on 2026-12-28: `flai/internal/serve/statejob.go` still calls `klusterSkip`, which drops the actions, and I-0531 is open for it.

Sources: TH-1624, S-1033, I-0531, S-1035.
