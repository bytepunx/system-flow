---
id: T-4840
type: task
nature: improvement
title: The rules on the list move from mcpserver to their domains, with the tests that check them
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:58Z
updated: 2027-01-02T09:54:06Z
transitions: []
stream: S-1125
tags: [cli]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml, flai/internal/mcpserver/every_tool_test.go, flai/internal/mcpserver/testdata/every_tool.json, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/mcpserver/review_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mcpserver/thread_request.go, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/release/evaluate.go, flai/internal/release/evaluate_test.go, flai/internal/release/remote.go, flai/internal/release/remote_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemnew/itemnew.go, flai/internal/itemnew/itemnew_test.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/guard/shared.go, flai/internal/guard/shared_test.go, flai/internal/workflow/workflow.go, flai/internal/workflow/workflow_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_items.go, flai/cmd/agent.go, flai/cmd/criteria.go, flai/cmd/edit.go, flai/cmd/issue.go, flai/cmd/move.go, flai/cmd/preference.go, flai/cmd/storycommit.go, flai/cmd/thread_acceptance.go, flai/cmd/thread_decide.go]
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
# T-4840 The rules on the list move from mcpserver to their domains, with the tests that check them

## Work

Criteria 3 and 5. Its place in the plan: after the list, which says what moves, and after the test that calls every tool, which guards each move.

Move each rule the list names to its domain, with the tests that check it. Where a rule is written twice, keep one copy and have both entry points call it. Leave the other tests of `mcpserver` where they are.

Remove the file of schemas and answers that T-4852 wrote once the last move matches it, and keep its test of a call for every tool.

## Done when

- Each rule on the list is in its domain, and neither `mcpserver` nor `flai/cmd` holds a second copy.
- The narrative names, for each test that moved, where it went, and no case is dropped.
- A tool called with input that does not parse, on a story that does not exist, and by a caller that may not call it still answers as before.
- The file of schemas and answers matched after the last move, and is gone.
- The tests of `./internal/mcpserver`, `./cmd`, `./internal/serve`, and each package that gained a rule pass, those that need real git too.

## Notes

Rewritten by planner-E-0048 on 2027-01-02, as TH-1826 narrowed the story to the rules, and completed the same day by planner-S-1125.

- **The two copies of a rule word it differently.** The command's refusals begin with `rule:` and name flags, and the tool's name arguments. Keep both as they are read today. T-4839's table says how each pair differs.
- **`flai move` runs the same review rules as `item_move`.** `flai/cmd/move.go` takes them from `mcpserver` today, so it changes with them.
- **The touches outside `mcpserver` are where the notes of T-4839 place each rule.** The list T-4839 writes decides, so change them with it.
- **The commands have no file of answers to be checked against.** T-4852's file guards the tools alone. Before a command's copy goes, see that a test of `cmd` holds its words and its exit code, and add one where none does.
- **The operator text guard reads `flai/cmd`, and not the domains.** A refusal that leaves `cmd` and names a command for the operator to type leaves the guard with nothing failing. Leave such words in `cmd`. If they must move, add the folder to `opScanned` in `flai/internal/serve/operator_text_test.go` and to the paths of the `operator-text` tier in `system-flow.yaml`.
- **Take the rules written twice first,** one rule to a commit, and those found only in `mcpserver` after. If the session has to end, each rule is then whole.
- **No file of `serve` or `threads` is left to change.** S-1136 moved `awaitsAnswer` to `threads`, so eight files left this task's touches.
