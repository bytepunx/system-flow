---
id: T-4776
type: task
nature: improvement
title: A workflow file that names a rule flai does not implement is run without that rule, by an ADR, and flai check still reports it as an error
status: done
parent: S-1109
owner: alex
created: 2026-12-30T15:31:43Z
updated: 2026-12-31T10:37:22Z
transitions:
  - to: ready
    at: 2026-12-31T10:30:55Z
    by: agent-S-1109
  - to: in-progress
    at: 2026-12-31T10:30:56Z
    by: agent-S-1109
  - to: done
    at: 2026-12-31T10:37:22Z
    by: agent-S-1109
stream: S-1109
tags: [cli, tests]
touches: [design/adrs/README.md, flai/internal/workflow/workflow.go, flai/internal/workflow/rules.go, flai/internal/workflow/validate.go, flai/internal/workflow/load.go, flai/internal/workflow/rules_test.go, flai/internal/workflow/load_test.go, flai/internal/workflow/baseline_test.go, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/workflow/baseline.go, flai/internal/workflow/migrate_test.go]
usage:
  source: log
  seconds: 386
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 190
      output: 7293
      cache_read: 1316481
      cache_write: 83572
      cost: 1.0785
    - model: claude-sonnet-5-6
      input: 53
      output: 26954
      cache_read: 2357882
      cache_write: 252772
      cost: 1.1374
---
# T-4776 A workflow file that names a rule flai does not implement is run without that rule, by an ADR, and flai check still reports it as an error

## Work

Waits for no task. Build it only once the solution is confirmed on the plan's thread.

`(*reader).transitions` in `flai/internal/workflow/workflow.go` refuses a file whose transition names a rule `LookupRule` does not know, under `workflow.rule`. `Load` turns that into a `*LoadError`, and `workitem.Open` then refuses the project ([ADR-0307](../../../design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md) §2).

1. Write the failing test first, in `load_test.go`: a project whose board is the baseline with one more rule, `signed-off`, on the move to review loads, and every other rule of the move is kept.
2. Have the parser take each unknown rule out of the transition's `Rules` and keep it on the transition in a field of its own, with its name, severity, and line. Every reader of `Rules`, such as `MoveRules` and the board's moves, then passes over it with no change.
3. Keep refusing what is wrong in any flai: a rule name that is not kebab-case, a severity that is neither `refuse` nor `warn`, and an unknown field, kind, effect, or `by`.
4. Have `Workflow.Findings` report each unknown rule under `workflow.rule` at error level, in the words and on the line the parser gives today, and add that a newer flai may have written it. Have `Load` and the `refused` of `checker.workflow` in `check_workflow.go` leave that one code out of what refuses the file.
5. Record the decision with `flai adr new`, refining ADR-0307 §2 and ADR-0301 §4. Say that the rule is skipped with a warning at each move, that `flai check` still fails so a misspelled rule cannot land, that everything else ADR-0307 refuses is still refused, and that the rule names join the fields file so that `flai.minimum` ends the skip. Give the rejected alternatives: refusing the move, and only documenting the order of a release and a board change.

`TestParseRefusesAnUnknownRule` in `rules_test.go` asserts the old refusal: rewrite it to the new behavior.

## Done when

- [ ] A test loads a board naming a rule flai lacks, and shows the transition keeps its other rules in order and lists the unknown one apart; it fails without the change
- [ ] A test shows two unknown rules, on one transition and on two, are each kept and each reported on its own line
- [ ] Tests show `Load` still refuses a rule name that is not kebab-case, an unknown severity on a known and on an unknown rule, an unknown field, and a board with no pull that also names an unknown rule
- [ ] A test shows `flai check` reports `workflow.rule` as an error on the rule's line, and still judges the items and the suites against the project's own board
- [ ] A test shows the baseline and the template's board name no unknown rule, which parsing alone no longer proves
- [ ] The ADR is accepted and the ADR index lists it
- [ ] The tests of `./internal/workflow` and `./internal/check` pass under `-short`

## Notes
