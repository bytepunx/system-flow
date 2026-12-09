---
id: TH-1398
title: "The planner cannot start: the project's HTTP MCP server is not running"
anchor:
  path: wip/kanban/stories/S-0901-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md
  item: S-0901
status: open
participants: [orchestrator]
created: 2026-12-09T02:28:31Z
updated: 2026-12-09T02:28:31Z
---

# TH-1398 The planner cannot start: the project's HTTP MCP server is not running

On wip/kanban/stories/S-0901-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md.

## Entries

### 2026-12-09T02:28:31Z orchestrator
**Recommended:** start the project's MCP server on the host. Either restart `flai host`, which starts it for every project `flai serve` serves, or run this in the project:

```sh
flai mcp start
```

**What happened:** I asked for the planner on S-0901, the first story `flai plan --candidates` lists. flai refused:

```text
could not be started: harness container reaches flai's MCP server over HTTP, and the project's is not running: flai host starts it for every project flai serve serves, or run flai mcp start in the project, and start the agent again
```

**What waits on it:** 18 backlog stories have no plan (S-0901 to S-0920). The ready column is empty, and the only promote candidate is S-0241, which stays blocked (TH-1165). So no story can be pulled until the planners run.

**Meanwhile:** I accepted S-0918 and published flai 1.115.30. I start the planners on the next run after the server is up.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.
