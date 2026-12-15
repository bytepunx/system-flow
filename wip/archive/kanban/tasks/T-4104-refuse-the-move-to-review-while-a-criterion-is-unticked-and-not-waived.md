---
id: T-4104
type: task
nature: remediation
title: Refuse the move to review while a criterion is unticked and not waived
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:36Z
updated: 2026-12-15T21:19:53Z
transitions:
  - to: ready
    at: 2026-12-15T20:48:45Z
    by: agent-S-0969
  - to: in-progress
    at: 2026-12-15T20:48:45Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T21:19:53Z
    by: agent-S-0969
stream: S-0969
tags: [cli]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, flai/internal/workflow/rules_test.go, design/workflows/board.md, template/root/design/workflows/board.md, flai/internal/mcpserver/server.go, flai/internal/mcpserver/review_test.go, flai/cmd/move_test.go, design/system/kluster.md, flai/cmd/forge_test.go, flai/cmd/move.go, flai/cmd/move_sendback_test.go, flai/cmd/queue_test.go, flai/cmd/serve_actions_test.go, flai/cmd/stream_diff_test.go, flai/cmd/testdata/e2e-suites-board.md, flai/cmd/workitems_test.go, flai/internal/context/context.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/hostapi/writes_test.go, flai/internal/mcpserver/server_test.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/serve_test.go, flai/internal/workflow/testdata/e2e-board.md, flai/internal/workitem/narrative_test.go, flai/internal/workitem/workitem_test.go]
after: [T-4102]
usage:
  source: log
  seconds: 1868
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2830
      output: 30136
      cache_read: 3922328
      cache_write: 210138
      cost: 3.0757
---
# T-4104 Refuse the move to review while a criterion is unticked and not waived

## Work

- In `flai/internal/workitem/rules.go`, make `criteria-ticked` pass over a criterion the operator waived, reading the waiver through `itemedit` as T-4102 gives it, so the rule's count and `uncheckedCount` agree with `flai criteria list`. Its refusal at review names the criteria left by number and says to tick each one verified with `flai criteria tick`, or to ask the operator on a thread on the story, opened `operator_only`, to waive it. Its refusal at done is unchanged and still counts a waived criterion as unticked. The warning text stays for a project's workflow file that keeps `severity: warn` at review.
- Set `criteria-ticked` on the move from in-progress to review to refuse, dropping `severity: warn`, in the baseline flai carries (`flai/internal/workflow/baseline/board.md`), this repository's `design/workflows/board.md`, and the template's `template/root/design/workflows/board.md`.
- `flai/internal/mcpserver/server.go`'s `ReviewKluster.Warnings` matches the warning by its words (D-0721): keep it matching under `warn`, and make sure a refused move still says what the story's kluster namespace shows, as it did under the warning.
- Update the tests that assert the warning at review: `flai/internal/workitem/rules_test.go` (`TestMoveToReviewWarnsOfUntickedCriteria`, `TestBaselineRulesWarn`, `TestMoveRulesNameTheStateTheMoveGoesTo`), `flai/internal/workflow/baseline_test.go` (`TestBaselineRulesAreTodays`), `flai/internal/workflow/rules_test.go` (`TestMoveRules`), `flai/internal/mcpserver/review_test.go`, and `flai/cmd/move_test.go`.

Waits for T-4102: the rule reads the waiver T-4102 records.

## Done when

- A move to review of a story with an unticked, unwaived criterion is refused through `flai move`, `item_move`, and the host action `item.move`, naming the criteria; with each unticked criterion waived it passes; with every criterion ticked it passes with no warning.
- A move to done still refuses a waived, unticked criterion.
- A workflow file with `severity: warn` at review still warns, with today's words.
- `flai test` passes on the changed paths.

## Notes
