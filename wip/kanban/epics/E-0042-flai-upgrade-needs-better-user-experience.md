---
id: E-0042
type: epic
nature: feature
title: flai upgrade needs better user experience
status: backlog
owner: alex
created: 2026-12-19T19:30:15Z
updated: 2026-12-19T19:30:15Z
transitions: []
tags: [dashboard, cli]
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

## Notes
