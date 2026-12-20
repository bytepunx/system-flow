---
id: E-0042
type: epic
nature: feature
title: flai upgrade needs better user experience
status: done
owner: alex
created: 2026-12-19T19:30:15Z
updated: 2026-12-20T08:14:02Z
transitions:
  - to: ready
    at: 2026-12-19T19:52:51Z
    by: alex
  - to: in-progress
    at: 2026-12-19T19:52:59Z
    by: agent-S-1015
  - to: review
    at: 2026-12-20T08:13:14Z
    by: flai
  - to: validating
    at: 2026-12-20T08:13:14Z
    by: flai
  - to: done
    at: 2026-12-20T08:14:02Z
    by: orchestrator
tags: [dashboard, cli]
usage:
  source: sum
  seconds: 40160
  priced_by: harness
  turns:
    - day: 2026-12-19
      ceremony: 3
      work: 131
    - day: 2026-12-20
      ceremony: 11
      test_runs: 4
      work: 350
  subagents:
    - type: general-purpose
      runs: 28
      calls: 1190
      cost: 66.5258
      last: 2026-12-20T07:47:24Z
  models:
    - model: claude-opus-5-5
      input: 9724
      output: 1435577
      cache_read: 258897859
      cache_write: 8621473
      cost: 132.3806
  strategic:
    - kind: planner
      seconds: 1165
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 74
          output: 40407
          cache_read: 2929075
          cache_write: 131125
          cost: 0.1972
        - model: claude-opus-5-5
          input: 122
          output: 93889
          cache_read: 16274355
          cache_write: 371132
          cost: 8.1022
    - kind: orchestrator
      seconds: 794
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 255
          output: 1809
          cache_read: 9114377
          cache_write: 1282993
          cost: 3.8347
        - model: claude-sonnet-5-5
          input: 52
          output: 1207
          cache_read: 521118
          cache_write: 296661
          cost: 0.693
cost_of_delay:
  inputs:
    penalty_per_week: 500
    by: alex
    at: 2026-12-19T19:30:15Z
---
# E-0042 flai upgrade needs better user experience

## Outcome

Right now, flai upgrade is essentially unusable for an operator who does not want to hand-merge every single template file in order to take advantage of new features.

It’s also only available from a command line, there does not appear to be any way to manage this from the dashboard.

We need to build an interactive experience that:

1. creates a new branch for the template to upgrade in with the replace all flag.

2. launches a merge agent that is capable of taking project specific template changes and layering them into/over the latest template changes so that customizations made for the project are not lost (example build and test customizations)

3. presents the operator with a page that shows the list of files (vertical rail/file explorer style) and a status next to each to show which merges the operator has approved and which are pending.

4. for each file, when the operator is viewing it, each line should be colored coded with an icon to show its provenance - baseline template entries not changed should show as a contrast blue, entries from the project should show as green, deleted lines from the template should show as deep pink (there shouldn’t be any) and deleted template lines as red (shouldn’t be any) and conflicting sections that need a users input as orange.

5. like the github code review style page, collapsible interactive blocks beneath pink, red, and orange should allow the operator and agent to interact regarding how to handle it. context buttons to restore original content, approve the erasure, or discuss the merge approach should present themselves so that the operator and agent can collaborate on how to finalize a change.  Solved lines or blocks should resolve to a gold color.

6. per file, the operator can accept the state of the file as it is on disk and once all files are accepted, (include an accept all button as well) the agent should commit the changes on the branch and then merge those onto the main branch with a commit that summarizes the template upgrade.

## Stories
- S-1015 An ADR fixes how an assisted template upgrade runs on its own branch, with a merge agent and a review page, and settles its choices with the operator
- S-1016 flai upgrade diff shows each line of a template upgrade with its provenance against the previous template version
- S-1017 A template upgrade runs on its own branch and worktree, each file is approved one by one or all at once, and the finished upgrade lands on main in one summarising commit
- S-1018 A merger agent layers a project's own changes over the new template in an upgrade's worktree, block by block, and records how it settled each
- S-1019 The dashboard drives a template upgrade session through upgrade host methods behind the template upgrade host action
- S-1020 The dashboard's Upgrade page lists an upgrade's files in a rail with their approval status and colours each line by its provenance
- S-1021 A block of a template upgrade is restored, its erasure approved, or its merge discussed with the merger, through flai upgrade block and an upgrade.block host method
- S-1022 On the Upgrade page, a collapsible block under each deep pink, red, and orange section restores, approves, or discusses it with the merger, and a settled block turns gold

## Notes
- 2026-12-19T19:52:51Z: moved to ready: follows S-1015, which moved to ready
- 2026-12-19T19:52:59Z: moved to in-progress: follows S-1015, which moved to in-progress
- 2026-12-20T08:13:14Z: moved to review: follows S-1022, which moved to validating
- 2026-12-20T08:13:14Z: moved to validating: follows S-1022, which moved to validating
- 2026-12-20T08:14:02Z: moved to done: follows S-1022, which moved to done
