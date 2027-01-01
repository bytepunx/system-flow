---
id: S-1125
type: story
nature: improvement
title: The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:48Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, mcp]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/mcpserver/every_tool_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/mcpserver/review_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, flai/internal/mcpserver/timing_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/mcpserver/orchestrator_threads_test.go, flai/internal/mcpserver/subproject_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/release/evaluate.go, flai/internal/release/evaluate_test.go, flai/internal/release/remote.go, flai/internal/release/remote_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemnew/itemnew.go, flai/internal/itemnew/itemnew_test.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/messages/messages_test.go, flai/internal/storystart/start_test.go, flai/internal/taskdone/taskdone_test.go, flai/internal/serve/agents_activity.go, flai/cmd/agent.go, flai/cmd/issue.go, design/system/flaiover-dashboard.md, flai/internal/mcpserver/testdata/every_tool.json, flai/cmd/move.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/agents_test.go]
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
      seconds: 209
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 23349
          cache_read: 1568443
          cache_write: 123264
          cost: 1.7669
    - kind: orchestrator
      seconds: 226
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 300
          cache_read: 1991742
          cache_write: 400366
          cost: 3.0688
draft: true
forecast:
  duration: 3h
  delivery: 2027-01-03T00:56:00Z
  basis: "Its own forecast of 3h; 34th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123 and S-1124."
  by: flai
  at: 2027-01-01T03:20:53Z
---
# S-1125 The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain

## Goal

`mcpserver` is thin, as the epic asks of both entry points. A story that changes how items, issues, or messages behave finds its tests in their packages, and the MCP server's own tests are short enough to run for any domain a tool reaches.

## Acceptance criteria

- [ ] `code-domains.md` lists what logic `mcpserver` holds beyond reading a tool's input, calling a domain, and shaping its answer. Each entry has moved to its domain, or has the reason it stays.
- [ ] Each test of `mcpserver` that checks a domain's behaviour has moved to that domain, or is shortened to what the tool adds: its input, its answer, its refusal, and who may call it. The narrative lists each and the test that now covers the case.
- [ ] Behaviour is unchanged. Every tool's schema and answers are the same.
- [ ] A test calls every tool the server lists through the server once, so that a change to a domain's interface that breaks a tool fails there.
- [ ] `flai/domains.yaml` is current, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the time of `mcpserver`'s short tests before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the change is kept.

## Tasks
- T-4839 Each mcpserver test and each piece of its logic is listed as a tool's own or a domain's
- T-4840 Behaviour tests and the rules they check move from mcpserver to their domains
- T-4841 The figures of the thinner MCP server go into code-domains.md
- T-4851 The mcpserver tests that hold a wait run on the tests' clock, and the sub-project tests build flai once
- T-4852 One test calls every tool the MCP server lists, and keeps the schemas and answers the moves are checked against

## Notes

- `mcpserver` has 6,700 lines of source and 17,500 of tests, so what it holds too much of is tests.

### Planning

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1125. TH-1814 summarises the plan, whose tasks, touches, and forecast the orchestrator approved there. The four callers below were added to the touches after that approval.

- **Decided on TH-1814 by the orchestrator:**
  - The story stays a draft until S-1117 is accepted. Then put its scope to the operator on a new thread, with S-1117's figures: narrow it to the rules `mcpserver` holds or repeats, as the planner recommends, build it as it stands, or keep only T-4851.
  - T-4840 is split now: T-4852 writes the test that calls every tool, and T-4840 makes the moves it guards.
- **Why narrow it.** The figures, from eight whole test runs of 15 and 16 November, summed test by test:
  - The tests that `-short` runs took 55 s. 16 of them that hold a wait took 22 s, and two that build flai 4.5 s.
  - The eight files with the most domain tests took about 12 s without their waits. So moving tests can save 12 s of test time at most, half of that on the two cores of a close-out.
  - Two tests that prime this repository took 67 s more. `-short` leaves them out.
  - 52 test functions are newer than those runs, so S-1117 measures the package again.
- **What `mcpserver` also holds too much of is rules**: about 24 pieces, some 1,200 lines, by a first read. The notes of T-4839 list the main ones, with those that exist twice.
- **For S-1117, judge the two reasons apart.** T-4809 proposes dropping a split whose expected saving is under the noise of the runs. By test time alone this story would probably be dropped. The reason to keep it is the rules, which the epic's third outcome asks to have out of the entry points.
- **For S-1117, how to check these figures.** `scripts/test-cost.sh` prints one time for the whole of `mcpserver`. Sum the times by test file, from the `go test -json` output of the same run.
- **For S-1117, the question of domains.** S-1123 selects tests by domain, so a rule moved into `threads` or `workitem` is tested with all that depends on them. TH-1813 leaves the same question open for S-1124, until `flai/domains.yaml` is written.
- `after` S-1121: this story reads the rule S-1121 leaves in `code-domains.md` on what stays in an entry point's tests, and the figure that says whether moving tests pays.
- The layers: T-4839 and T-4851, then T-4852, then T-4840, then T-4841. T-4851 and T-4852 are new. They change tests only and read nothing of S-1121.
- Touches, all files:
  - Declared by planner-E-0048 and kept: layout, the files with the most test lines, and the source each tests. `domains.yaml` and `code-domains.md` come from S-1117, and `flai-cli.md` is design.
  - Added for T-4851: the test files that hold a wait or build flai, from a search for the calls: `timing_test.go`, `inbox_test.go`, `orchestrator_threads_test.go`, and `subproject_test.go`.
  - Added for T-4852, new files: `every_tool_test.go`, and `testdata/every_tool.json`, which T-4840 removes at its end.
  - Added as holding rules, layout: `permission.go` and `shared.go` with their tests, and `review_test.go`.
  - Added as the likely homes of those rules, layout: files of `threads`, `kluster`, `release`, `issues`, `itemedit`, `itemnew`, `harness`, `workitem`, `inbox`, and `manifest`, with their tests, and the test files of `messages`, `storystart`, and `taskdone`. T-4839's list decides which of them stay.
  - Added as holding the second copy of a rule: `agent.go` and `issue.go` in `flai/cmd`, and `agents_activity.go` of `serve`, whose code S-1122 may have moved by then.
  - Added as callers of a rule that moves, from `flai touches suggest --refs`: `flai/cmd/move.go`, which runs the review rules of `server.go`, and `plan.go`, `role.go`, and `agents_test.go` of `serve`, which call its copy of `awaitsAnswer`. Left out: `refused_thread.go` of `serve` and `hostchecks_test.go` of `check`, whose `refusedAgent` is another thing of the same name.
  - Added as design: `flaiover-dashboard.md`, which lists functions of `mcpserver` by file and line.
  - Left out: `queue.go` of `mcpserver`, whose rule T-4845 of S-1121 moves, and the documents `flai touches suggest` lists, such as `docs/users/flai.md`. They change with a tool's behaviour, and this story changes none.
- Forecast 3h, up from 2h, against the 2h46m `flai forecast` gives from 72 touches and the criteria. The rules move into about ten packages, and each moved test is read and rewritten. Splitting T-4840 adds no work.
- Delivery 2027-01-03T05:48:00Z is the playout's 05:34, moved by that difference. It counts the 28 stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
