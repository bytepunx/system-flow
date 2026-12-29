---
id: T-4578
type: task
nature: remediation
title: The criteria-ticked rule and flai check pass over a waived criterion at done
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:17Z
updated: 2026-12-29T06:38:53Z
transitions:
  - to: ready
    at: 2026-12-29T06:22:51Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T06:22:52Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T06:38:53Z
    by: agent-S-1070
stream: S-1070
tags: [cli]
touches: [flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/workitem_test.go, flai/internal/workitem/item.go, flai/internal/workflow/rules.go, flai/internal/check/check_items.go, flai/internal/check/check_docs.go, flai/internal/check/items_test.go, "flaiover/src/routes/api/items/[id]/criteria/+server.ts"]
after: [T-4577]
usage:
  source: log
  seconds: 961
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 140
      output: 10414
      cache_read: 1196214
      cache_write: 136592
      cost: 1.2389
---
# T-4578 The criteria-ticked rule and flai check pass over a waived criterion at done

## Work

It waits for T-4577, whose ADR says when a criterion is satisfied.

- `flai/internal/workitem/waivers.go`: add one function that answers the boxes neither ticked nor waived, from a body and its waivers, over `Boxes` and `WaiverOf`. Every reader of this story uses it, so that the rule is written once. Correct the comment on `Waiver`, and the one on `Item.Waivers` in `item.go`, which say a waiver is only for review.
- `flai/internal/workitem/rules.go`: `openCriteria` uses it for every transition and drops its exception for a state of the `accepted` kind. The refusal at done keeps its words, `<id> has unchecked acceptance criteria`: the review page matches them exactly (`acceptHolds` in `flaiover/src/lib/review.ts`). S-1064 also changes this function's rule: sync first if it has landed.
- `flai/internal/workflow/rules.go`: the rule's description says ticked or waived by the operator.
- `flai/internal/check/check_items.go`: `story.unchecked` reports only a criterion neither ticked nor waived. Remove `hasUnchecked` from `check_docs.go` once nothing reads it. Without this, the first story accepted with a waiver makes `flai check --strict` fail on main for every story after it.

Tests, in the files named in the touches:

- Done passes with every criterion ticked or waived.
- Done refuses with one waived and one not, with a waiver whose criterion was reworded, and with no waiver.
- `story.unchecked` is reported for the same three on a done story, and not for one whose unticked criteria are all waived, archived or not.
- `TestMoveToReviewRefusesACriterionNeitherTickedNorWaived` and the story in `workitem_test.go` that waives `works` assert the old refusal at done: change them to the new rule.

## Done when

- The cases above are tested and pass.
- No code outside `waivers.go` in these packages decides for itself whether a waiver satisfies a criterion.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1070.
