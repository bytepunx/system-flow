---
id: T-5025
type: task
nature: remediation
title: The orchestrator's permission checks read system-flow.yaml at each call, so a permission turned on or off holds at the next one
status: backlog
parent: S-1162
owner: alex
created: 2027-01-02T11:31:37Z
updated: 2027-01-02T11:31:37Z
transitions: []
stream: S-1162
tags: [cli]
touches: [flai/internal/workitem/promotable.go, flai/internal/workitem/promotable_test.go, flai/internal/workitem/promote_test.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_outcome.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/queue_test.go, flai/internal/mcpserver/accept_test.go, flai/cmd/mcp_judge_test.go]
---
# T-5025 The orchestrator's permission checks read system-flow.yaml at each call, so a permission turned on or off holds at the next one

## Work

Write the test that reproduces I-0591 first, in `flai/cmd/mcp_judge_test.go`, over `newJudgedLab`. The orchestrator calls a tool over HTTP with its permission off and is refused. `lab.settings` turns the permission on while the server runs, and the same call is made again. Today the judge lets it through and the tool refuses it. `TestMCPOverHTTPLogsTheOrchestratorsRefusal` calls the judge alone after `lab.settings`, which is why no test sees the fault.

The cause is in `flai/internal/workitem/promotable.go`. `Repo.OrchestratorPermits` and `Repo.OrchestratorSetsCostOfDelay` read `r.Manifest`, which `workitem.Open` read once, and `flai mcp http` keeps that `Repo` for as long as it runs.

- Have both read `system-flow.yaml` under `r.Root` at each call, as `Repo.SharedClaims` in `hold.go` does for the same reason. Every orchestrator check a tool makes on the server's own `Repo` goes through these two, so no tool needs a change of its own here.
- Put the read in one method of `Repo` that returns the manifest as the file has it now, or an error. The story's next task, on the policies, uses it too. Do not replace `r.Manifest`: concurrent calls read that field with no lock.
- When the file cannot be read, refuse the call and name the file and the error. Do not fall back to the manifest read at the open, as `SharedClaims` does: `flai guard` takes every permission as off then, and the tool must not be laxer.
- `orchestratorAccepts` in `hostapi/writes_spec.go` and `orchestratorResolves` in `hostapi/writes_outcome.go` load the manifest themselves and call the method on a `Repo` with no root. Move the check and its words into a function that takes the permissions, and have the method and those two call it.

Some tests turn a permission on by setting `repo.Manifest.Orchestration.Permissions` in memory, and will be refused once the file decides. Have them write the manifest file instead, with one helper per package: `promote_test.go` in `workitem`, and `items_write_test.go`, `orchestrate_test.go`, `queue_test.go`, and `accept_test.go` in `mcpserver`.

The task waits for none.

## Done when

- A test over HTTP shows a permission turned on after the server started letting the orchestrator's next call through, and the same permission turned off again refusing the one after. It fails without the fix.
- A test in `workitem` shows, on one open `Repo`, that `OrchestratorPermits` and `OrchestratorSetsCostOfDelay` follow the file when a permission goes on and off.
- The failure cases are covered: a manifest that does not parse and one that is missing each refuse the call and name the file.
- The refusal for a permission that is off reads as it does today, from the tools, from the flai commands, and from the host API.
- `flai test` passes on the changed paths, and so does `flai test --suite integration-changed` on them, since many packages import `workitem`.

## Notes
