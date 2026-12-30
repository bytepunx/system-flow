---
id: T-4701
type: task
nature: remediation
title: Every write of an agent block refuses an option its harness refuses, from the command line, the MCP tools, and the dashboard
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:37:58Z
updated: 2026-12-30T14:30:59Z
transitions:
  - to: ready
    at: 2026-12-30T13:31:18Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T13:31:19Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T14:30:59Z
    by: agent-S-1091
stream: S-1091
tags: [cli]
touches: [flai/cmd/agent.go, flai/cmd/edit.go, flai/cmd/items.go, flai/cmd/manifest.go, flai/cmd/agent_test.go, flai/cmd/edit_test.go, flai/cmd/manifest_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/hostapi/writes_test.go, docs/users/flai-reference.md, flai/cmd/check.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/internal/config/usedby.go, flai/internal/config/usedby_test.go, flai/internal/harness/refused.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/mcpserver/server.go]
after: [T-4699]
usage:
  source: log
  seconds: 3580
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 667
      output: 45885
      cache_read: 5345414
      cache_write: 666580
      cost: 5.7919
---
# T-4701 Every write of an agent block refuses an option its harness refuses, from the command line, the MCP tools, and the dashboard

## Work

Waits for T-4699, whose function it calls. Each writer resolves the harness with `config.AgentStart.ResolveHarness` for the project's main checkout, and refuses with nothing written:

- `flai agent set` (`agent.go`), on the whole block as it would be after the change. This is the write that took `--role-config=explore.effort=medium` on 2026-12-24.
- `flai edit` and `flai story new` (`edit.go`, `items.go`), on what the caller gives laid over what is there.
- `flai manifest set` (`manifest.go`), on each agent key it sets, with the key as the refusal's field.
- `item_new` and `item_edit` (`items_write.go`), beside `retiredProvider`.

The dashboard's `settings.default_agent`, `settings.manifest`, `item.new`, and `item.edit` run those commands, so they refuse too. `flai/internal/hostapi/writes_test.go` holds that the Agents page gets the reason with the key path as its first words, so that it shows beside **Options**.

As the ADR of T-4698 decides, a story made with only the project's default is made even when the default is refused, with a warning on the command's error stream or in the tool's answer. When the host configuration cannot be read or the harness does not resolve, the write is taken as today.

Each refusal says how to go on: leave the option out, or remove it with `--role-config <role>.<key>=`. Regenerate `docs/users/flai-reference.md` with `make flai-reference` if a command's help changes.

## Done when

- A test runs the command of I-0586, `flai agent set --replace --harness=claude-code --model=claude-opus-5-5 --config=effort=high --role-model=explore=claude-haiku-5-5 --role-config=explore.effort=medium`. It is refused, and `system-flow.yaml` is unchanged and nothing is committed.
- Tests cover the refusal through each of `flai edit`, `flai story new`, `flai manifest set planning.agent=…`, `item_new`, `item_edit`, and the host API's `settings.default_agent`, with the file unchanged each time.
- Tests cover the removal of a refused option that is already there, which is taken; another field changed while a refused option stays; and a harness of the project's own name whose type is `claude-code`.
- Tests cover an unreadable host configuration, a harness that does not resolve, and a story made with a refused default. Each write is taken, and the last one warns.
- No test reads the host's own configuration file.

## Notes
