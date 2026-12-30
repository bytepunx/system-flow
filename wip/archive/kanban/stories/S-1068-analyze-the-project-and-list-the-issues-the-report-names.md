---
id: S-1068
type: story
nature: improvement
title: Analyze the project and list the issues the report names
status: done
owner: alex
created: 2026-12-28T06:00:10Z
updated: 2026-12-30T06:21:34Z
transitions:
  - to: ready
    at: 2026-12-28T06:00:13Z
    by: flai-serve
  - to: in-progress
    at: 2026-12-30T05:45:55Z
    by: agent-S-1068
  - to: review
    at: 2026-12-30T05:58:37Z
    by: agent-S-1068
  - to: validate
    at: 2026-12-30T06:20:09Z
    by: flai
  - to: done
    at: 2026-12-30T06:21:34Z
    by: orchestrator
tags: []
touches: [wip/kanban/stories/S-1068-analyze-the-project-and-list-the-issues-the-report-names.md, design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md, design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md, design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md, design/issues/I-0514-a-story-whose-branch-changes-a-role-file-or-a-formula-is-not-held-for-the.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/I-0588-a-flai-actions-block-in-text-that-flai-quotes-into-its-own-thread-entry-is-read.md, design/issues/summary.md, design/issues/I-0589-the-analysis-cadence-formula-s-step-2-lists-no-issue-when-the-analyzer-files.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 769
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 1
      work: 29
  models:
    - model: claude-opus-5-6
      input: 66
      output: 14530
      cache_read: 6318934
      cache_write: 247360
      cost: 3.5335
  strategic:
    - kind: orchestrator
      seconds: 72
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 8
          output: 48
          cache_read: 420698
          cache_write: 61560
          cost: 0.6021
        - model: claude-sonnet-5-6
          input: 4
          output: 23
          cache_read: 111938
          cache_write: 41373
          cost: 0.0799
formula: analysis-cadence
evidence:
  - criterion: Run the analyzer and write its report
    task: T-4551
    by: agent-S-1068
    at: 2026-12-30T05:58:32Z
  - criterion: List the open issues the analyzer's report names
    task: T-4552
    by: agent-S-1068
    at: 2026-12-30T05:58:32Z
---
# S-1068 Analyze the project and list the issues the report names

## Goal

Run the analyzer on its focus, or on all three, and list the open issues its report names, for the operator to choose stories from at acceptance.

## Acceptance criteria

- [x] Run the analyzer and write its report
- [x] List the open issues the analyzer's report names

## Tasks
- T-4551 Run the analyzer and write its report
- T-4552 List the open issues the analyzer's report names

## Notes

Made by `flai formula run analysis-cadence` from `design/workflows/formulas/analysis-cadence.md`, with the inputs `focus=`.

The analyzer wrote `design/analysis/2026-12-30-all.md` in the main checkout, over 2026-11-30 to 2026-12-30. Its nine open issues are on this story's branch, so step 2, run in the main checkout, exited 0 and listed none of them (I-0589). The same listing in the worktree gave these nine:

| Issue | Class | Title | Story that links it |
|-------|-------|-------|---------------------|
| I-0478 | impression | The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold | S-1086 |
| I-0479 | impression | flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link | S-1087 |
| I-0513 | defect | CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger | S-1088 |
| I-0514 | impression | A story whose branch changes a role file or a formula is not held for the operator at acceptance, as one that changes the workflow file is | S-0997 |
| I-0551 | efficiency | Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict | none |
| I-0575 | blocker | flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence | none |
| I-0586 | defect | A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed | none |
| I-0587 | efficiency | A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main | none |
| I-0588 | impression | A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator | none |

I-0586, I-0587, and I-0588 are new; the analyzer bumped the other six.

S-1086, S-1087, and S-1088 are backlog drafts this story's agent made, for the operator to finalize or cancel. `flai check` warned `issues.no-story` on their three issues, open more than a week, which stopped T-4551's close.

This story also filed I-0589, a defect the report does not name: the formula's step 2 reads the main checkout, where an instance's issues are not.
- 2026-12-30T06:20:09Z: moved to validate: approved by orchestrator at 2026-12-30T06:18:35Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 6b19bcd013aefdc55db61516e6e0ff8ff16ccfb7
- Lane: S-1068-20261230T062010Z
- Enqueued verified: 5286cae9d99ad3932726faa18afcc5430a98a345
- At: 2026-12-30T06:21:34Z

Verdict: approve. Both criteria are met at 5286cae9d99ad3932726faa18afcc5430a98a345. This is an analysis-cadence formula instance, so each criterion's evidence is its step's task. The report, design/analysis/2026-12-30-all.md, is on main, not in the branch diff. The list of its nine open issues is in the story's Notes; the formula's own listing in the main checkout came back empty (I-0589).

- 1: T-4551 done
- 2: T-4552 done
