---
id: S-1125
type: story
nature: improvement
title: The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:00:48Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, mcp]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 2h
  delivery: 2027-01-03T07:44:00Z
  basis: "Its own forecast of 2h; 30th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123 and S-1124."
  by: flai
  at: 2026-12-31T13:20:53Z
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
- T-4840 Behaviour tests move from mcpserver to their domains, and one test calls every tool once
- T-4841 The figures of the thinner MCP server go into code-domains.md

## Notes

- `mcpserver` has 6,700 lines of source and 17,500 of tests, so what it holds too much of is tests.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1121: this story reads the rule S-1121 leaves in `code-domains.md` on what stays in an entry point's tests, and the figure that says whether moving tests pays.
- S-1117's figures may show that `mcpserver`'s short tests cost little. Then this story should be dropped, or cut to its first and fourth criteria.
- Touches: layout, the files with the most test lines, and the source each tests. S-1117's figures may name others.
- Forecast 2h, against the 1h9m `flai forecast` gives from the touches and the criteria. It reads 17,500 lines of tests to choose what moves, and adds a call for every tool.
- Delivery 2027-01-03T06:28:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
