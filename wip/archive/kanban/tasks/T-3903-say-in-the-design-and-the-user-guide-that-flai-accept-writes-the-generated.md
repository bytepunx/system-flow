---
id: T-3903
type: task
nature: improvement
title: Say in the design and the user guide that flai accept writes the generated files again before it commits
status: done
parent: S-0916
owner: alex
created: 2026-12-09T05:10:28Z
updated: 2026-12-10T01:54:41Z
transitions:
  - to: ready
    at: 2026-12-10T01:41:46Z
    by: agent-S-0916
  - to: in-progress
    at: 2026-12-10T01:41:46Z
    by: agent-S-0916
  - to: done
    at: 2026-12-10T01:54:41Z
    by: agent-S-0916
stream: S-0916
tags: [flai, accept, issues, docs]
touches: [design/system/continuous-improvement.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md]
after: [T-3901]
usage:
  source: log
  seconds: 775
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 45
      output: 338
      cache_read: 1875126
      cache_write: 53845
      cost: 0.7631
---
# T-3903 Say in the design and the user guide that flai accept writes the generated files again before it commits

## Work

Record the rule T-3901's ADR decides where the design and the user guide describe the generated files. It waits for T-3901, whose ADR it links. It runs beside the code task, with no path in common.

- `design/system/continuous-improvement.md`, in the summary's paragraph that cites ADR-0098 and ADR-0286: acceptance writes `summary.md` again from the files it commits.
- `design/system/workflow.md`, in "The generated indexes" bullet.
- `design/system/flai-cli.md`, in the `flai accept` row, where the shared set's commit is described.
- `docs/users/flai.md`, where `flai accept`'s shared set or the issue summary is described.

Link the ADR from each. Write in the present tense, with no story ID as a forward reference.

## Done when

- The four documents state the rule and link the ADR.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
