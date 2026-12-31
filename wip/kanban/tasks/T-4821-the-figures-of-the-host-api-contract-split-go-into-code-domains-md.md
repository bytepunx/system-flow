---
id: T-4821
type: task
nature: improvement
title: The figures of the host API contract split go into code-domains.md
status: backlog
parent: S-1120
owner: agent
created: 2026-12-31T13:02:23Z
updated: 2026-12-31T13:36:45Z
transitions: []
stream: S-1120
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/conventions/code-quality.md]
after: [T-4817, T-4844]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 21
          cache_read: 121190
          cache_write: 37451
          cost: 0.2036
---
# T-4821 The figures of the host API contract split go into code-domains.md

## Work

Criterion 6. It waits for T-4817, after which `serve` no longer reaches the handlers.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row: the packages a change to a handler selects, before and after. Describe the contract in the section on the host API's domain as the interface it offers. Update the package tree in `flai-cli.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1120 on 2026-12-31:

- **It also waits for T-4844,** which takes the handlers out of serve's tests. `scripts/test-cost.sh` counts the imports of test files, so without T-4844 the row would still show `serve`.
- **Say what each part moved.** Most of the fall in what `flai test --suite integration-changed` selects comes from one test of `check`. The planner counts 46 packages today, 5 once that test uses the contract, and 3 after T-4844. Give the figure after each, so that the split is judged on its own share.
- **Two more documents name what moves.** `code-quality.md`, below its marker, says a method that needs state of flai serve's process adds a field to `Host` in `flai/internal/hostapi/writes_actions.go`: name the new file. The tables of `flaiover-dashboard.md` name lines of `writes_actions.go` and `images.go` for the descriptions of the host actions, a journal label, and `ErrNoImages`: correct those that moved.
- **`flaiover-dashboard.md` also lists the folders `operator_text_test.go` reads.** T-4817 adds the contract package to them, so add it to that sentence.
