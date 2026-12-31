---
id: T-4840
type: task
nature: improvement
title: Behaviour tests and the rules they check move from mcpserver to their domains
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:58Z
updated: 2026-12-31T14:38:49Z
transitions: []
stream: S-1125
tags: [cli]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml, flai/internal/mcpserver/every_tool_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/mcpserver/review_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/release/evaluate.go, flai/internal/release/evaluate_test.go, flai/internal/release/remote.go, flai/internal/release/remote_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemnew/itemnew.go, flai/internal/itemnew/itemnew_test.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/messages/messages_test.go, flai/internal/storystart/start_test.go, flai/internal/taskdone/taskdone_test.go, flai/internal/serve/agents_activity.go, flai/cmd/agent.go, flai/cmd/issue.go, flai/internal/mcpserver/testdata/every_tool.json, flai/cmd/move.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/agents_test.go]
after: [T-4839, T-4852]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 25
          cache_read: 211083
          cache_write: 31012
          cost: 0.3106
---
# T-4840 Behaviour tests and the rules they check move from mcpserver to their domains

## Work

Criteria 2, 3, and 5. Its place in the plan: after the list, which says what moves, and after the test that calls every tool, which guards each move.

Move the logic the list names to its domain, then the tests of a domain's behaviour. Where the domain already covers the case, shorten the tool's test to its input, its answer, and its refusal. Remove the file of schemas and answers that T-4852 wrote once the last move matches it, and keep its test of a call for every tool.

## Done when

- The list in the narrative names, for each test changed or gone, the test that covers its case now.
- A tool called with input that does not parse, on a story that does not exist, and by a caller that may not call it still answers as before.
- The tools' schemas are the same, compared before and after, and the tests of `./internal/mcpserver` and each package that gained tests pass, those that need real git too.
- The file of schemas and answers matched after the last move, and is gone.

## Notes

- Revisited by planner-S-1125 on 2026-12-31. The test that calls every tool was the rest of this task, and is T-4852 now, as TH-1814 decided.
- The two copies of `refusedAgent` differ: the tool's refusal begins with `rule:`. Keep both as they are read today.
- `flai move` runs the same review rules as `item_move`: `flai/cmd/move.go` takes them from `mcpserver` today, so it changes with them. Run the tests of `./cmd` and `./internal/serve` as well, since both call rules that move.
- The touches outside `mcpserver` are where the notes of T-4839 place each rule. The list T-4839 writes decides, so change them with it.
