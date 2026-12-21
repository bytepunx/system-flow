---
id: S-1025
type: story
nature: improvement
title: Analyze the project and list the issues the report names
status: done
owner: alex
created: 2026-12-21T06:00:06Z
updated: 2026-12-21T07:59:41Z
transitions:
  - to: ready
    at: 2026-12-21T06:00:08Z
    by: flai-serve
  - to: in-progress
    at: 2026-12-21T07:48:00Z
    by: agent-S-1025
  - to: review
    at: 2026-12-21T07:58:03Z
    by: agent-S-1025
  - to: validating
    at: 2026-12-21T07:59:28Z
    by: flai
  - to: done
    at: 2026-12-21T07:59:41Z
    by: orchestrator
tags: []
touches: [wip/kanban/stories/S-1025-analyze-the-project-and-list-the-issues-the-report-names.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 609
  priced_by: harness
  turns:
    - day: 2026-12-21
      work: 35
  models:
    - model: claude-opus-5-5
      input: 74
      output: 9835
      cache_read: 6378278
      cache_write: 197962
      cost: 3.0563
  strategic:
    - kind: orchestrator
      seconds: 41
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 41
          cache_read: 350013
          cache_write: 84672
          cost: 0.1611
        - model: claude-sonnet-5-5
          input: 8
          output: 62
          cache_read: 80290
          cache_write: 35646
          cost: 0.0982
formula: analysis-cadence
---
# S-1025 Analyze the project and list the issues the report names

## Goal

Run the analyzer on its focus, or on all three, and list the open issues its report names, for the operator to choose stories from at acceptance.

## Acceptance criteria

- [x] Run the analyzer and write its report
- [x] List the open issues the analyzer's report names

## Tasks
- T-4351 Run the analyzer and write its report
- T-4352 List the open issues the analyzer's report names

## Notes

Made by `flai formula run analysis-cadence` from `design/workflows/formulas/analysis-cadence.md`, with the inputs `focus=`.

The analyzer wrote `design/analysis/2026-12-21-all.md` in the main checkout, over 2026-11-21 to 2026-12-21. Step 2 listed the eight open issues it names:

| Issue | Class | Title | Stories that link it |
|-------|-------|-------|----------------------|
| I-0478 | impression | The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold | none |
| I-0479 | impression | flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link | none |
| I-0483 | efficiency | A budget or login hold is cleared early only in a shell, with flai serve budget clear | S-0977 |
| I-0506 | defect | flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does | S-1020 |
| I-0510 | defect | A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists | none |
| I-0512 | efficiency | A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days | none |
| I-0513 | defect | CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger | none |
| I-0514 | impression | A story whose branch changes a role file or a formula is not held for the operator at acceptance, as one that changes the workflow file is | none |

I-0512, I-0513, and I-0514 are new; the analyzer bumped the other five.
- 2026-12-21T07:59:28Z: moved to validating: approved by orchestrator at 2026-12-21T07:59:18Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: e89fef0bae50d6c5f37dce07de2c6905320cf1c6
- Lane: S-1025-20261221T075937Z
- Enqueued verified: e89fef0bae50d6c5f37dce07de2c6905320cf1c6
- At: 2026-12-21T07:59:41Z

Verdict: pass at e89fef0bae50d6c5f37dce07de2c6905320cf1c6. Both steps of the analysis-cadence instance are done and the branch changes nothing, as the formula expects. The table lists the eight open issues the report files or bumps; the report's prose also mentions I-0490, I-0503, I-0504 and I-0505, which the step's command does not print.

- 1: T-4351 done
- 2: T-4352 done
