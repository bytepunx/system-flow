---
id: D-0689
title: "A flai MCP tool a strategic role is granted under a permission needs more than its role files: its Gated and PlainGated rows in flai/internal/roles/conditions.go for flai check's roles.grant, the permission's refusal text in guard_refusals.go, and its refusal to a story's agent in the guard"
kind: decision
sources: [S-0845, T-3589, S-0973, T-4118, S-0974, T-4123, S-0976, S-0978, S-1131, S-1136]
topics: [flai, go, orchestration, code]
paths: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/call.go, flai/internal/guard/documents.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/roles/roles.go, design/workflows/roles/assistant.md, flai/internal/mcpserver/orchestrate.go, flai/cmd/mcp_http.go]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [E-0040, S-0973, S-0976, S-0978, S-1002, S-1131, T-4867]
---

# D-0689 A flai MCP tool a strategic role is granted under a permission needs more than its role files: its Gated and PlainGated rows in flai/internal/roles/conditions.go for flai check's roles.grant, the permission's refusal text in guard_refusals.go, and its refusal to a story's agent in the guard

S-0845 gave the orchestrator the MCP tool `resolve` under `accept_reviews` (ADR-0331). Its task T-3589 granted the tool in the orchestrator's role files, and its sub-agent stopped there. The story's agent recorded what was still missing, in its Decisions (`wip/archive/agents/S-0845.md`):

> T-3589's sub-agent left the guard's refusal of resolve to a story's agent, its accept_reviews refusal text, and flai check's roles.grant row for resolve undone, outside its touches; I added them (call.go, guard_refusals.go, roles/conditions.go and its test) and widened T-3589's touches.

So a task that grants a new MCP tool to a strategic role under a permission touches these files beside the three role files (`design/workflows/roles/<name>.md`, its template copy, and `flai/internal/roles/baseline/<name>.md`, D-0433):

- `flai/internal/roles/conditions.go`: a `Gated` row naming the tool and its permission, such as `{"resolve", AcceptReviews, ""}`, and the tool's name in `PlainGated`. Without them `flai check` reports `roles.grant` on a role file that names the tool. Its test is `conditions_test.go`.
- `flai/internal/guard/guard_refusals.go`: the refusal text that names the permission the call needs.
- `flai/internal/guard/call.go`: the guard's refusal of the tool to a story's agent.

The story also found where the limit was enforced before the fix: "T-3590's serve test passes on main too: flai serve already took a resolve request from any By. What used to stop the orchestrator was the CLI's refusal". A test of who may ask for a `flai serve` job therefore belongs with the CLI command or the guard, not with the serve job alone.

A shell command granted under a permission needs the same rows. S-0973 granted the assistant `git clone` and `flai import` under `import_projects` ([ADR-0381](../adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md)), and put both commands' `Gated` and `PlainGated` rows in T-4118, the task that changed the role files, citing this entry. `git clone` is no flai command or MCP tool, so `call()` in `flai/internal/roles/roles.go` needed a case for it too: a role file may name no other git command.

A tool the MCP server itself keeps to one role needs its caller check widened too. S-0974 granted the assistant `release_publish` under `publish_repos` ([ADR-0383](../adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md)), and found the role file and the guard were not enough, from its Decisions (`wip/archive/agents/S-0974.md`):

> `release_publish` refuses in `flai mcp` itself every caller but the orchestrator (ADR-0094), so this story changes it too, which its touches did not name: the task's close widens them.

That check is in the tool's handler, `releasePublish` in `flai/internal/mcpserver/orchestrate.go`, and the HTTP server gives a bound caller its role in `flai/cmd/mcp_http.go`. So a story that grants a second role a tool the orchestrator alone could call names both files in its touches. The server checks the role, not `publish_repos`, since only the guard knows what the operator allowed for one message.

A command that no setting allows in one of its forms needs a third row. S-0976 granted the assistant `git add`, `git commit`, and `git tag` under `commit_repos`, and `npm publish`, `pnpm publish`, and `yarn publish` under `publish_packages` ([ADR-0386](../adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md)), and cited this entry (`wip/archive/agents/S-0976.md`): "A granted call has its Gated, PlainGated, and Never rows and its refusal text, as D-0689 says." In `conditions.go`, a `Never` row with an `Unless` condition forbids the call in this project whatever the settings, and lets it stand only under `outside-project`; the plain `git tag` row that was there had to change to that form. One condition may stand under several permissions (its `Also`), and then the `Gated` rows decide which permission opens which call. A program other than flai and git, as npm is, also needs its case in `call()` in `flai/internal/roles/roles.go`.

A call no permission gates needs none of these rows. S-0978 gave the assistant `flai issue new` and `bump` with `--upstream` ([ADR-0387](../adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md)) and cited this entry for leaving them out (`wip/archive/agents/S-0978.md`): "A permission gates neither `--upstream` form, so D-0689's table rows are not needed: the role file already grants `flai issue new` and `bump` without one."

A command that other roles' files could already name plainly needs one more row. S-1131 granted the assistant `flai doc save`, `flai file save`, and `flai adr` under `edit_documents` ([ADR-0434](../adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md)) and cited this entry. A `PlainGated` row alone would have `flai check` report `roles.grant` on any project's role file that names them. So they are also in `AssistantGated` in `conditions.go`, which holds the assistant's file alone to the permission, "so that no project's role file breaks on an upgrade" (`wip/archive/agents/S-1131.md`, Decisions). The guard needs the same limit: the first version of its document rule held every role and would have refused such a file's commands. `TestADefinedRoleWritesDocumentsItsFileNamesPlainly` in `flai/internal/guard/documents_test.go` holds that.

A call that belongs to one role whatever the settings needs one row of another kind. S-1136 made `thread_decide` and `flai thread decide` the delegate's alone. From its Decisions (`wip/archive/agents/S-1136.md`): "`roles.Forbidden` has `only`, the one role whose file may name a call, so that a decision is a `roles.grant` error in every other role's file." The field is `Only` in `conditions.go`. The same story met S-0974's gap again: over HTTP the caller's role comes from `flai/cmd/mcp_http.go`, and "T-4889's touches did not name that file". So a plan for a tool that judges its caller's role names `mcp_http.go` in its touches.

Sources: the Decisions of wip/archive/agents/S-0845.md, wip/archive/agents/S-0973.md, wip/archive/agents/S-0974.md, wip/archive/agents/S-0976.md, wip/archive/agents/S-0978.md, wip/archive/agents/S-1131.md, and wip/archive/agents/S-1136.md.
