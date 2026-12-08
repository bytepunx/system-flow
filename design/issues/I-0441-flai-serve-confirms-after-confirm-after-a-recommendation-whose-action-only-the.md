---
id: I-0441
title: flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed
class: efficiency
status: closed
count: 2
cost: 48h
first_reported: 2026-12-02T20:10:18Z
last_reported: 2026-12-07T06:09:45Z
updated: 2026-12-08T11:34:03Z
usage:
  strategic:
    - kind: analyzer
      seconds: 232
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 30
          output: 19347
          cache_read: 2905733
          cache_write: 104787
          cost: 3.0319
        - model: claude-haiku-5-5
          input: 69
          output: 29545
          cache_read: 3853476
          cache_write: 112758
          cost: 0.2382
---

# I-0441 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Description
flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Instances

### 2026-12-02T20:10:18Z
Report: design/analysis/2026-12-02-all.md.
Found by the analysis of 2026-12-02 (Finding 2). S-0864's branch records the same finding as I-0435 under this title, which main does not hold yet, so the two fold at its acceptance (ADR-0126). A confirmation by flai serve stands in for the operator's word but cannot do the operator's act: the recommendation named an edit of system-flow.yaml that the orchestrator would not make, the confirmation unblocked the story and started its agent, and the step failed the same way. The second wait, on TH-1350, lasted 14 hours.

### 2026-12-07T06:09:45Z
Report: design/analysis/2026-12-07-all.md.
The analyzer's run of 2026-12-07: the instance of 2026-12-02, flai serve's confirmation on TH-1349 after 48 hours of a recommendation only the operator could carry out, is now measured, since S-0864 has completed. No new instance, and no story carries the issue.

## Impact
TH-1349: the orchestrator's recommendation of 2026-11-30T06:03:55Z asked the operator to set analysis.agent back to claude-code and said "I change no files"; flai serve confirmed it at 2026-12-02T06:04:39Z "after 48h with no answer from the operator"; the journal shows agent-S-0864 started again at 06:04:40Z and the analyzer refused again at 06:04:59Z; TH-1350 then waited until the operator's entry at 2026-12-02T20:00:35Z. flai/internal/serve/confirm.go dueConfirmation qualifies a thread by opener, age, the operator-only mark, and no operator entry since; ADR-0206 item 4 and the convention reserve the mark for money and host changes, and a manifest setting the operator must change by hand is neither.

flai stats waiting.weeks[] 2026-W49 threads.timeout: count 1, total_seconds 172,927, the only timeout wait of the 30-day window to 2026-12-07; S-0864's cycle_time_seconds is 224,111. flai/internal/serve/confirm.go has no commit since 2026-12-02.

- time_lost_per_cycle: 48h

## Remediation

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Found by the analysis in [2026-12-07-all.md](../analysis/2026-12-07-all.md).

Story S-0893 remediates this issue, created from it at 2026-12-08T08:46:52Z.
Closed 2026-12-08T11:34:03Z: S-0893 (ADR-0345, refining ADR-0206). The opener's mark: flai thread new --operator-only and thread_open operator_only end a thread's opening entry with "For the operator alone: ...", and flai serve's confirmer (dueConfirmation) passes over such a thread while threads.ConfirmByTimeout refuses it. TestAThreadItsOpenerMarkedForTheOperatorAloneIsNotConfirmed in flai/internal/serve/confirm_test.go reproduces TH-1349. work-management.md tells a story's agent to use the mark. The orchestrator's operator_only mark now covers any act only the operator can carry out, in its role file, the strategic-agents convention, and the template.
