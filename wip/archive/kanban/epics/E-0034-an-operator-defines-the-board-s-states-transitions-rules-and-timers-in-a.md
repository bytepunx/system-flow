---
id: E-0034
type: epic
nature: feature
title: An operator defines the board's states, transitions, rules, and timers in a workflow file that flai interprets and enforces, starting from a baseline that is today's board
status: done
owner: alex
created: 2026-11-10T07:55:17Z
updated: 2026-11-29T08:26:06Z
transitions:
  - to: ready
    at: 2026-11-14T17:38:24Z
    by: alex
  - to: in-progress
    at: 2026-11-14T17:38:32Z
    by: agent-S-0736
  - to: review
    at: 2026-11-29T08:25:20Z
    by: agent-S-0813
  - to: done
    at: 2026-11-29T08:26:06Z
    by: alex
tags: [cli, dashboard, template]
topics: [cli, template]
usage:
  source: sum
  seconds: 137234
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-11-14
      ceremony: 6
      work: 146
    - day: 2026-11-15
      ceremony: 41
      test_runs: 9
      hand_edits: 3
      work: 1031
    - day: 2026-11-16
      work: 24
    - day: 2026-11-17
      ceremony: 22
      test_runs: 3
      hand_edits: 4
      work: 596
    - day: 2026-11-18
      ceremony: 15
      test_runs: 1
      work: 371
    - day: 2026-11-21
      ceremony: 16
      test_runs: 14
      work: 130
    - day: 2026-11-27
      ceremony: 1
      work: 59
    - day: 2026-11-28
      ceremony: 5
      test_runs: 6
      hand_edits: 1
      work: 212
    - day: 2026-11-29
      ceremony: 3
      test_runs: 1
      hand_edits: 2
      work: 159
  models:
    - model: claude-haiku-5-5
      input: 52
      output: 41828
      cache_read: 1688074
      cache_write: 228029
      cost: 0.1346
    - model: claude-opus-5-5
      input: 14460
      output: 4561910
      cache_read: 1286256129
      cache_write: 40676258
      cost: 606.6416
  strategic:
    - kind: planner
      seconds: 777
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 442
          output: 1511
          cache_read: 20538736
          cache_write: 1145073
          cost: 1.4757
        - model: claude-opus-5-5
          input: 820
          output: 79903
          cache_read: 71044308
          cache_write: 2412319
          cost: 24.288
    - kind: orchestrator
      seconds: 6594
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1786
          output: 13552
          cache_read: 70433416
          cache_write: 8698141
          cost: 24.1537
        - model: claude-sonnet-5-5
          input: 228
          output: 4343
          cache_read: 1873488
          cache_write: 1365471
          cost: 2.5787
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10h
    by: alex
    at: 2026-11-14T17:39:57Z
---
# E-0034 An operator defines the board's states, transitions, rules, and timers in a workflow file that flai interprets and enforces, starting from a baseline that is today's board

## Outcome

An operator changes the board by editing a workflow file, not flai's code. The file, under `design/workflows/`, names the states, the transitions between them, who may make each, the rules each must pass, and the timers measured across them. flai interprets it and enforces it everywhere a move is made: `flai move`, `flai accept`, MCP's `item_move`, the dashboard, `flai serve`, and `flai check`. A project with no workflow file runs the baseline flai carries, as a project with no role file does ([ADR-0207](../../../design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)), and the baseline is today's board exactly: the same six states, the same transitions, the same rules, the same figures.

What is fixed in code today, and becomes data:

| Today | Where | In the workflow file |
|-------|-------|----------------------|
| Six states, a closed list | `flai/internal/workitem/item.go` | The states, each with a name, a kind, the item types it takes, whether it has a WIP limit, and whether it has an order |
| The transition map | `flai/internal/workitem/rules.go` | The transitions, each with its from and to, who may make it, and whether it needs a reason |
| The rules in `Repo.Move` | `flai/internal/workitem/rules.go` | The rules each transition names, from a vocabulary flai implements, each refusing or warning |
| What a state means to flai | About 320 references in 20 packages | The state's kind and the transition's effect, which the code reads in place of a state's name |
| Lead, cycle, queue, and review time | `flai/internal/metrics`, `design/system/metrics.md` | The timers, each from one point in the workflow to another, or the sum of the time in the states it names |
| The columns, three lists | `flaiover/src` | Nothing: the dashboard reads the columns and the timers from flai |

A state's kind is what lets flai and the charts work on a workflow they have never seen: a queue, active work, a wait on someone else, accepted, or cancelled. A transition's effect names what flai does with it besides the move: the pull that starts a story's agent, the acceptance that merges and archives, a send back. A state's name is then only a name.

The timers are what makes time tracking flexible. Every state change is already recorded in an item's `transitions` ([ADR-0004](../../../design/adrs/0004-workflow-states-and-transitions.md)), so a timer is a reading of that history, and adding or changing one needs no new data and applies to past items too. The baseline's timers are the metrics as they stand. An operator adds a timer of their own, such as the time from the first move to review to the acceptance, and `flai stats` and the dashboard's charts report it beside the others.

Done when an operator adds a state between `in-progress` and `review` with a rule and a timer of its own, in the workflow file alone, and the board, the moves, the check, the agents' pull, the acceptance, and the charts all follow it with no change to flai or flaiover.

## Stories
- S-0736 An ADR fixes the workflow file's format and place under design/workflows, its state kinds, transition effects, rules, and timers, and how a workflow changes with items on the board
- S-0737 flai reads the baseline workflow it carries, and the board's states and transition map come from it with nothing else changed
- S-0738 The rules Repo.Move enforces are named rules from a vocabulary flai implements, listed on the baseline's transitions, each refusing or warning
- S-0739 workitem's epic following, board view, task plan, holds, order, and promotion read a state's kind instead of its name
- S-0741 flai check validates the workflow and the items against it, and its item rules read a state's kind instead of its name
- S-0742 flai serve starts, restarts, and stops agents, plans again, and finds its reasons by a state's kind and a transition's effect instead of a state's name
- S-0743 flai serve's kluster deploys, forge pass, and merge queue act on a state's kind and a transition's effect instead of review and done
- S-0744 flai move, flai accept, the formula commands, and the acceptance preview act on a transition's effect and who may make it instead of a state's name
- S-0746 The MCP tools, story start, task done, the sync, item edits, and the inbox act on a state's kind and who may make a transition instead of a state's name
- S-0747 The host API's writes, kluster, components, and people methods act on a state's kind and who may make a transition instead of a state's name
- S-0748 A role file's to-review and to-backlog conditions become one condition that names any state the workflow has, and the baseline role files use it
- S-0749 The guard, messages between stories, forecasts, prime packs, the release evaluation, the digest, and turn counts read a state's kind instead of its name
- S-0750 flai stats computes lead, cycle, queue, and review time from the baseline workflow's timers, and the metrics read a state's kind, with every figure byte for byte as today
- S-0752 flai stats reports each timer a workflow defines beside the baseline's figures, for every item and over the window, past items included
- S-0753 The dashboard's board draws the columns, their kinds, and the moves between them from what flai gives, and holds no list of states of its own
- S-0754 The dashboard's charts draw the workflow's states and each timer it defines from what flai gives, and an operator's own timer gets a chart beside lead and cycle time
- S-0755 flai reads a project's own workflow file in place of the baseline, the template ships the baseline, flai upgrade keeps the project's file, and the guides say how to change the board
- S-0756 In a project made from the template, a state added between in-progress and review with a rule and a timer of its own, in the workflow file alone, is followed by the board, the moves, the check, the pull, the acceptance, and the charts
- S-0758 The dashboard's item page, inbox, review, activity, deployments, task plan, and cards read a state's kind from flai instead of comparing its name
- S-0805 A tier in the manifest belongs to a suite, flai test --suite runs one, and the template's tiers are labelled static, behavior, integration, and smoke
- S-0806 The workflow file takes verify on a transition, runs on a state, and verify_at for the batch, the publish, and CI, and the baseline and the template's file give today's behaviour
- S-0807 A story's move needs the suites its transition's verify lists to have passed at its head, and the close-out runs the suites its next transitions need
- S-0808 The acceptance's gates, the merge queue's eligibility, queue_tiers, and verify_behind_main, judge only the suites the accept transition's verify lists
- S-0809 The merge queue's batch runs the suites verify_at.batch lists over the merge of its stories
- S-0810 flai serve runs a state's suites and the cluster's deploy and checks as a job when a story enters it, skips the cluster's steps where none is configured, and sends the story back when a step fails
- S-0811 The release's publish runs the suites verify_at.publish lists at the main branch's head before it tags, and publishes nothing when one fails
- S-0812 flai test --at ci runs the suites verify_at.ci lists, and the template's and this repository's CI call it
- S-0813 A tier's queue and when are read as the suites of the batch and the move to review, flai upgrade writes them into a project's file, and the two keys are retired
- S-0814 The review page and the board show the suites each step needs and ran, and follow a state's job in the activity stream
- S-0815 In a project made from the template, review needs only the fast suites and an integration state between review and done deploys where a cluster is configured and runs the integration and smoke suites

## Notes

- The states and the state machine are ADR-0003's and ADR-0004's closed lists. The first story writes the ADR that supersedes that part of them and fixes the file's format, where it lives under `design/workflows/`, and the vocabulary of kinds, effects, and rules. No other story starts before it is accepted.
- The metrics definitions are the contract between `flai stats` and the dashboard and change only with an ADR. The timers' story writes it, and keeps every figure the baseline reports today byte for byte, tested against the existing fixtures.
- The rules are a vocabulary flai implements, as a role file's conditions are (`flai/internal/roles/conditions.go`), not an expression language. The baseline's are today's: acceptance criteria present, not a draft, at least one task, no open question in the narrative, nothing uncommitted in the worktree, every criterion ticked, every child closed. A rule the vocabulary lacks is a story that adds it.
- A role file's `when: to-review` and `when: to-backlog` become one condition that takes any state the workflow names.
- `flai check` validates the file and the items against it: a state no transition reaches, a state with no way to an accepted or cancelled one, a workflow with no pull or no acceptance, a timer that names a state the file lacks, and an item in a state the file lacks, with what to do about each.
- Changing a workflow with items on the board needs a rule of its own: renaming or removing a state says where its items go and how its history reads in the timers. The ADR decides it.
- The file is code the operator runs, as every file under `design/workflows/` is: it changes through a story the operator accepts, and no role may edit it.
- A proposed order, each a story or a few, for the planner to draft:
  1. The ADR and the design: the file's format, the kinds, the effects, the rule vocabulary, the timers, and migration.
  2. flai reads the baseline workflow it carries, and the states and the transition map come from it. Nothing else changes.
  3. The rules in `Repo.Move` become named rules the baseline's transitions list.
  4. Each package that names a state reads its kind or a transition's effect instead: `serve`, `check`, `cmd`, `preview`, `messages`, `mergequeue`, `planning`, `mcpserver`, `hostapi`, and the rest, one story for each group that can land alone.
  5. The timers: `flai stats` computes the baseline's figures from the file, then an operator's own.
  6. The dashboard reads the columns, their kinds, and the timers from flai, for the board and for every chart.
  7. A project's own workflow file: `flai check` validates it, `flai upgrade` keeps it, the template ships the baseline, and the operators' and users' guides say how to change it.
  8. The epic's closing story makes the change in Outcome's last paragraph in a project made from the template, end to end.
- Out of scope: more than one workflow in a project, a workflow per epic, and a workflow editor in the dashboard. Epics and tasks keep following the one workflow, with the item types each state and transition takes saying where they differ, as a task's move from `in-progress` to `done` does today.
- 2026-11-14T17:38:24Z: moved to ready: follows S-0736, which moved to ready
- 2026-11-14T17:38:32Z: moved to in-progress: follows S-0736, which moved to in-progress
- 2026-11-29T08:25:20Z: moved to review: follows S-0813, which moved to review
- 2026-11-29T08:26:06Z: moved to done: follows S-0813, which moved to done
