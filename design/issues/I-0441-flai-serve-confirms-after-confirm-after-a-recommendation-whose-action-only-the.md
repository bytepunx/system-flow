---
id: I-0441
title: flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed
class: efficiency
status: open
count: 1
first_reported: 2026-12-02T20:10:18Z
last_reported: 2026-12-02T20:10:18Z
updated: 2026-12-02T20:10:18Z
usage:
  strategic:
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 34
          output: 14895
          cache_read: 2105039
          cache_write: 49846
          cost: 0.1326
---

# I-0441 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Description
flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Instances

### 2026-12-02T20:10:18Z
Report: design/analysis/2026-12-02-all.md.
Found by the analysis of 2026-12-02 (Finding 2). S-0864's branch records the same finding as I-0435 under this title, which main does not hold yet, so the two fold at its acceptance (ADR-0126). A confirmation by flai serve stands in for the operator's word but cannot do the operator's act: the recommendation named an edit of system-flow.yaml that the orchestrator would not make, the confirmation unblocked the story and started its agent, and the step failed the same way. The second wait, on TH-1350, lasted 14 hours.

## Impact
TH-1349: the orchestrator's recommendation of 2026-11-30T06:03:55Z asked the operator to set analysis.agent back to claude-code and said "I change no files"; flai serve confirmed it at 2026-12-02T06:04:39Z "after 48h with no answer from the operator"; the journal shows agent-S-0864 started again at 06:04:40Z and the analyzer refused again at 06:04:59Z; TH-1350 then waited until the operator's entry at 2026-12-02T20:00:35Z. flai/internal/serve/confirm.go dueConfirmation qualifies a thread by opener, age, the operator-only mark, and no operator entry since; ADR-0206 item 4 and the convention reserve the mark for money and host changes, and a manifest setting the operator must change by hand is neither.

- time_lost_per_cycle: 14h

## Remediation

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).
