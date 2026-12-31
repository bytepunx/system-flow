---
id: T-4840
type: task
nature: improvement
title: Behaviour tests move from mcpserver to their domains, and one test calls every tool once
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:58Z
updated: 2026-12-31T13:04:25Z
transitions: []
stream: S-1125
tags: [cli]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/messages.go, flai/internal/mcpserver/messages_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/prime_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/story_start.go, flai/internal/mcpserver/story_start_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/domains.yaml]
after: [T-4839]
---
# T-4840 Behaviour tests move from mcpserver to their domains, and one test calls every tool once

## Work

Criteria 2 to 5. Its place in the plan: after the list, which says what moves.

Move the logic the list names to its domain, then the tests of a domain's behaviour. Where the domain already covers the case, shorten the tool's test to its input, its answer, and its refusal. Add a test that lists the tools through the server, calls each once on a scratch project, and fails on a tool it has no call for, so that a new tool needs one.

## Done when

- The list in the narrative names, for each test changed or gone, the test that covers its case now.
- The new test covers each tool's success or its expected refusal, and fails when a tool is added without a call.
- A tool called with input that does not parse, on a story that does not exist, and by a caller that may not call it still answers as before.
- The tools' schemas are the same, compared before and after, and the tests of `./internal/mcpserver` and each package that gained tests pass, those that need real git too.

## Notes
