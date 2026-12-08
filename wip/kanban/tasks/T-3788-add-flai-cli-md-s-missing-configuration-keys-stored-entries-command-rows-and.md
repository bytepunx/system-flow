---
id: T-3788
type: task
nature: remediation
title: Add flai-cli.md's missing configuration keys, stored entries, command rows, and the subprojects MCP tools
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:30Z
updated: 2026-12-08T10:28:29Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:53Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:28:29Z
    by: agent-S-0892
stream: S-0892
tags: [docs, flai]
touches: [design/system/flai-cli.md]
usage:
  source: log
  seconds: 336
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 65
      output: 14291
      cache_read: 3000439
      cache_write: 122297
      cost: 1.6522
---
# T-3788 Add flai-cli.md's missing configuration keys, stored entries, command rows, and the subprojects MCP tools

## Work

`design/system/flai-cli.md` lacks what the code has gained. Waits for no task: the test task reads this file after it.

- § Configuration: add `dashboard.no_restart` (`flai/internal/config/config.go`) to the configuration it describes, and the stored entries `components` and `mcp` (the `Components` and `MCP` fields) beside `host_actions`, `agent`, `checks`, `forges`, `notify`, and `import_roots`.
- § Commands: add `max-servers` to the `flai serve components` row (`flai/cmd/serve_components.go`), `--with-limit` to `flai kluster deployments` (`flai/cmd/kluster.go`), and `--ready` to the `flai formula run` row (`flai/cmd/formula.go`).
- The MCP tools: name `subprojects` and `subproject_edit` (`flai/internal/mcpserver/subproject.go`) where the page lists the server's tools, linking `project-manifest.md` for what they do.

Read each from the code; say only what it does. Bump the page's `updated`.

## Done when

- Each key, stored entry, flag, and tool above is on the page with what the code does.
- The markdown lint passes on the page.

## Notes
