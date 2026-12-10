---
id: T-3871
type: task
nature: improvement
title: Parse and check the path condition on a transition's verify in the workflow file
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:14Z
updated: 2026-12-09T21:47:20Z
transitions:
  - to: ready
    at: 2026-12-09T21:20:03Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:20:03Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T21:47:20Z
    by: agent-S-0917
stream: S-0917
tags: [flai]
touches: [flai/internal/workflow/suites.go, flai/internal/workflow/suites_test.go, flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workflow/baseline.go, flai/internal/workflow/baseline_test.go, flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/verify/select.go, flai/internal/verify/select_test.go]
after: [T-3867]
usage:
  source: log
  seconds: 1637
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 287
      output: 34632
      cache_read: 4709792
      cache_write: 340412
      cost: 3.4928
---
# T-3871 Parse and check the path condition on a transition's verify in the workflow file

## Work

It waits for T-3867, whose ADR fixes the key's shape and meaning.

- Give `workflow.Verify` the `when` map the ADR names, parsed in `Verify.UnmarshalYAML`, in both its list and its mapping forms, and checked in the reader's `verify`: a suite in `when` that the `verify` does not name, an empty pattern list, and an invalid pattern are each a problem, with its line, as the parser reports the other keys'. Validate the patterns with `manifest.Claims`, exporting a wrapper of `patternProblem` if needed.
- Add `when` to the strict decoder's keys, `verifyFields` in `fields.go`, and to `flai/internal/workitem/front-matter-fields.txt`, so that `TestFieldsAreTheDecodersKeys` holds.
- Copy `when` wherever a `Verify` is cloned: `Clone` in `baseline.go` and `VerifyOf` in `rules.go`.
- Give `Workflow` a method that, from a transition's `verify`, the story's claim, and the paths its branch changes, answers the suites the move needs and those it leaves to the batch. Match the patterns as `verify` matches a tier's `when` today (`firstMatching` in `flai/internal/verify/select.go`), so both read one language. Move the matcher to `workflow` or export it, whichever keeps the import graph acyclic.
- Have `flai check`'s workflow rules report the same problems as findings.

## Done when

- A file whose transition gives `verify.when`, with `suites: all` and with a list, parses, and the method answers the needed and the left suites for a matching and a non-matching story, in `suites_test.go`.
- A `when` naming a suite the `verify` does not name, an empty list, and an invalid pattern are each refused with their line, in `suites_test.go`, and reported by `flai check` in `workflow_test.go`.
- `Clone` and `VerifyOf` keep `when`, in `baseline_test.go` and `rules_test.go`.
- A file with no `when` parses and answers as before.
- `flai test` passes on the changed paths.

## Notes
