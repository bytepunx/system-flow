---
id: T-4262
type: task
nature: feature
title: flai role list, item_get, flai show, and the story's dashboard page show the story role that works each story
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:16Z
updated: 2026-12-29T21:34:41Z
transitions: []
stream: S-1005
tags: [cli, dashboard]
touches: [flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/items.go, flai/cmd/show_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, docs/users/flai-reference.md]
after: [T-4260]
---
# T-4262 flai role list, item_get, flai show, and the story's dashboard page show the story role that works each story

## Work

List every story role in `flai role list`. Give a story's resolved role in `itemOut` in `flai/internal/mcpserver/server.go`, in the tool's description in `folder.go`, and in `flai show`. Show it beside the story's agent on `flaiover/src/routes/items/[id]/+page.svelte`, through `agentLine` in `flaiover/src/lib/agent.ts` or beside it. Waits for T-4260, whose resolution it shows; it shares no path with T-4261 and runs beside it.

## Done when

- Tests cover a story whose role no file defines, which is shown by its name and as missing.
- `role_test.go` and `server_test.go` cover the role, the dashboard shows it, and flaiover's lint and tests pass.

## Notes

- Re-plan by planner-S-1005: five touches added for the dashboard's path to the role.
  - The item page reads an item through the host API's `item.get`, not through `item_get`. Its answer is `ItemWithChildren` in `flai/internal/hostapi/hostapi.go`, which `itemById` and `fromFlai` in `flaiover/src/lib/server/repo.ts` map.
  - A role resolved from the epic or the manifest's mapping is not in the item's front matter. It reaches the page only if `item.get` answers it.
  - `flai/internal/hostapi/hostapi_test.go`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, and `flaiover/src/lib/agent.test.ts` cover the answer, the page, and `agentLine`.
- Planner (planner-S-1005, 2026-12-29): `docs/users/flai-reference.md` added. Run `make flai-reference` when the help of `flai role list` or `flai show` changes, or `TestReferenceIsCurrent` fails here.
