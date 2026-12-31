---
id: T-4764
type: task
nature: remediation
title: The design and the user guide say what the lane's suites are judged over, and what flai verify --over does
status: done
parent: S-1104
owner: alex
created: 2026-12-30T15:13:38Z
updated: 2026-12-31T08:36:04Z
transitions:
  - to: ready
    at: 2026-12-31T08:28:53Z
    by: agent-S-1104
  - to: in-progress
    at: 2026-12-31T08:28:53Z
    by: agent-S-1104
  - to: done
    at: 2026-12-31T08:36:04Z
    by: agent-S-1104
stream: S-1104
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md]
after: [T-4763]
usage:
  source: log
  seconds: 431
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 83
      output: 2988
      cache_read: 391850
      cache_write: 28005
      cost: 0.3625
---
# T-4764 The design and the user guide say what the lane's suites are judged over, and what flai verify --over does

## Work

Waits for T-4763, whose behaviour these describe. Link T-4762's ADR from each design passage, and state the rule once, in `workflow.md`.

- `design/system/workflow.md`, How flai serve runs the lane, **Which moves of main restart the job**: a list item of its own saying that each suite's `flai verify` judges the branch over `Base`, so main's move during the job never stops a suite at sync. Under What a state's `runs` starts, step 2 gives the command: say the lane adds `--over <Base>`.
- `design/system/flai-cli.md`: the `flai verify` row of the commands table gets the flag and what it refuses. **The state job in the lane** and **The state job (S-0810)** say where the commit comes from and who passes it.
- `design/system/workflow-agents.md`, the state job's item: the suite's command in the lane.
- `docs/users/flai.md`, Verify a story before review: a paragraph on `--over`, beside the one on `--suite`. Say that flai serve passes it in the lane and that a story's own close-out does not.

S-1097 changes sentences in the same three design files. Write each addition as a sentence or a list item of its own, so that the two merge.

## Done when

- No passage under `design/system` or `docs` says that a lane's suite stops when main moves during the job.
- The four files describe the behaviour T-4762 and T-4763 delivered, the refusals and the state that is not the lane included.
- `flai check --strict`, the markdown lint, and `flai test` pass on the changed files.

## Notes
