---
id: S-1125
type: story
nature: improvement
title: The MCP server's tests no longer wait, and the rules of the project it holds are in their domains
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:48Z
updated: 2027-01-02T11:01:45Z
transitions: []
tags: [cli]
topics: [testing, architecture, mcp]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/mcpserver/every_tool_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/mcpserver/review_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, flai/internal/mcpserver/timing_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/mcpserver/orchestrator_threads_test.go, flai/internal/mcpserver/subproject_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/release/evaluate.go, flai/internal/release/evaluate_test.go, flai/internal/release/remote.go, flai/internal/release/remote_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemnew/itemnew.go, flai/internal/itemnew/itemnew_test.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/serve/agents_activity.go, flai/cmd/agent.go, flai/cmd/issue.go, design/system/flaiover-dashboard.md, flai/internal/mcpserver/testdata/every_tool.json, flai/cmd/move.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/agents_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mcpserver/thread_request.go, flai/cmd/thread_decide.go, flai/cmd/thread_acceptance.go, flai/cmd/preference.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/guard/shared.go, flai/internal/guard/shared_test.go, flai/internal/workflow/workflow.go, flai/internal/workflow/workflow_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_items.go, flai/cmd/criteria.go, flai/cmd/edit.go, flai/cmd/storycommit.go, design/system/kluster.md, design/system/workflow.md, design/system/agent-coordination.md]
after: [S-1121]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 479
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 58
          output: 57115
          cache_read: 3851044
          cache_write: 376920
          cost: 4.9281
    - kind: orchestrator
      seconds: 315
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 68
          output: 464
          cache_read: 3035883
          cache_write: 553318
          cost: 4.5946
cost_of_delay:
  value: 59.06
  by: system-flow
  at: 2027-01-02T09:34:04Z
forecast:
  duration: 3h
  delivery: 2027-01-03T22:01:00Z
  basis: "Its own forecast of 3h; 27th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123 and S-1124."
  by: flai
  at: 2027-01-02T11:01:45Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:18Z
---
# S-1125 The MCP server's tests no longer wait, and the rules of the project it holds are in their domains

## Goal

A rule of the project that an agent meets through an MCP tool is written once, in its domain, where the commands and the dashboard meet it too. The MCP server's own tests are quick, because none waits out a real interval.

## Acceptance criteria

- [ ] `code-domains.md` lists the rules of the project `mcpserver` holds beyond reading a tool's input, calling a domain, and shaping its answer. Each has moved to its domain, or has the reason it stays.
- [ ] Each test of `mcpserver` that holds a wait runs on the tests' clock, save those that check real time and say so, and the tests that build flai share one build.
- [ ] Each rule that was written twice has one copy, and the tests of each rule that moved are in its domain. Behaviour is unchanged: every tool's schema and answers are the same.
- [ ] A test calls every tool the server lists through the server once, so that a change to a domain's interface that breaks a tool fails there.
- [ ] `flai/domains.yaml` is current, and the domain check passes with no new exception.
- [ ] `code-domains.md` has the time of `mcpserver`'s short tests before and after, against a target of 10 s less, and says why if the target is missed.

## Tasks
- T-4839 Each rule of the project that mcpserver holds is listed, with where it goes
- T-4840 The rules on the list move from mcpserver to their domains, with the tests that check them
- T-4841 The rules that moved and the time of mcpserver's tests go into code-domains.md
- T-4851 The mcpserver tests that hold a wait run on the tests' clock, and the sub-project tests build flai once
- T-4852 One test calls every tool the MCP server lists, and keeps the schemas and answers the moves are checked against

## Notes

- This story is judged by the rules it moves and not by test time, as `code-domains.md` says of it.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1125, whose plan the orchestrator approved on TH-1814, and narrowed on 2027-01-02 by planner-E-0048, as TH-1826 decided. Revisited again on 2027-01-02 by planner-S-1125, against the code of that day.

- **What the story is now:** the tests of a domain's behaviour stay in `mcpserver`, unless they check a rule that moves. S-1117 found that they are short, so moving them saves next to nothing.
- **What is left is two things.** The tests that hold a wait take about 13 s of the package's 32 s, and those that build flai about 3 s. The rules are some 1,200 lines by a first read.
- **Nine rules are written twice, not three.** The last visit found the other seven in `flai/cmd` or in another domain, and one of the first three was settled by S-1136. T-4839's notes have them in a table.
- **Imports decide some of the homes.** T-4839's notes say which: the review's threads go to `sendback` and not to `threads`, and who may decide a thread fits in `guard` and not in `decide`.
- `after` S-1121: this story reads the section S-1121 writes in `code-domains.md` on what an entry point keeps, which decides what counts as a rule here.
- The layers: T-4839 and T-4851, then T-4852, then T-4840, then T-4841.
- S-1129 does not wait for this story, since it is no split.
- Touches, all files:
  - Declared and kept: layout, the files of `mcpserver` that hold a rule or a wait, and their tests. `domains.yaml` and `code-domains.md` come from S-1117, and `flai-cli.md` is design.
  - New files, for T-4852: `every_tool_test.go`, and `testdata/every_tool.json`, which T-4840 removes at its end.
  - The likely homes of the rules, layout: files of `kluster`, `release`, `issues`, `itemedit`, `itemnew`, `harness`, `workitem`, `inbox`, `manifest`, `sendback`, `guard`, and `workflow`, with their tests. The last three are new on this visit. T-4839's list decides which of them stay.
  - The second copies, layout: `agent.go`, `issue.go`, `move.go`, `preference.go`, `thread_decide.go`, and `thread_acceptance.go` in `flai/cmd`, and, new on this visit, `criteria.go`, `edit.go`, and `storycommit.go` there, `rules.go` and `transition.go` of `workitem`, and `writes_describe.go` and `writes_items.go` of `hostapi`.
  - Kept, though no task changes them now: four files each of `threads` and `serve`. They were for `awaitsAnswer`, which S-1136 moved.
  - Design: `flaiover-dashboard.md`, which lists functions of `mcpserver` by file and line. New on this visit are `kluster.md`, `workflow.md`, and `agent-coordination.md`, which name code that may move.
  - From co-change: left out. `flai touches suggest` lists documents for users that change with a command, and this story changes no behaviour.
- Forecast 3h, up from 2h15m, against the 3h27m `flai forecast` gives. That counts 91 touches, some of which no task changes or T-4839 will drop. The rise is for the rules found to be written twice, and for two runs of all of flai's tests, which add 20 to 40 minutes.
- Cost of delay 59.06 USD a week, unchanged: its share of E-0048's 900, as set on TH-1863. S-1240's Notes say how the 900 are shared. `flai cod` gives 55.86, since it shares the 900 by forecast alone among all 14 open stories of the epic, three of which TH-1863 asks the operator to cancel. Raising this story's value for its longer forecast would take from the epic's others.
