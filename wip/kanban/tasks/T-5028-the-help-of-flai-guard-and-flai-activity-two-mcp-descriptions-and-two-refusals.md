---
id: T-5028
type: task
nature: remediation
title: The help of flai guard and flai activity, two MCP descriptions, and two refusals name every built-in role they are about, and tests hold them to the baseline roles
status: backlog
parent: S-1163
owner: alex
created: 2027-01-02T11:44:52Z
updated: 2027-01-02T11:44:52Z
transitions: []
stream: S-1163
tags: [cli, docs]
touches: [flai/cmd/guard.go, flai/cmd/activity.go, flai/cmd/role_names_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness.go, flai/internal/harness/role_names_test.go, flai/internal/mcpserver/activity.go, flai/internal/mcpserver/activity_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, docs/users/flai-reference.md]
---
# T-5028 The help of flai guard and flai activity, two MCP descriptions, and two refusals name every built-in role they are about, and tests hold them to the baseline roles

## Work

It waits for no task. It changes what the commands say and never what they do.

flai has seven built-in roles, and `roles.Baseline` in `flai/internal/roles/baseline.go` is the list: the planner, the orchestrator, the analyzer, the curator, the assistant, the merger, and the delegate. Find each place below by its words, since the lines I-0595 gives have moved. Read the code behind a sentence before you add a role to it.

- `flai/cmd/guard.go`. These leave out the assistant and the merger:
  - the `Short`;
  - the paragraph on a strategic role's own shell command that writes a file. The assistant's is governed by `run_commands`, and the merger's by the folders its file names;
  - the paragraph on `flai components`;
  - the paragraph on writing only as oneself, which holds every role but the orchestrator;
  - the paragraph that begins "With FLAI_ROLE set";
  - the paragraph on who may not start the analyzer or the curator.
- In the same help, the paragraphs on each role's session have none for the merger. Write one from `design/workflows/roles/merger.md`: what it may call, where it may edit in a template upgrade and in a story's rebase, and what it is refused.
- `flai/cmd/activity.go`, the help of `flai activity` and of `flai activity log`. Name the merger, and say that the assistant keeps no activity document (`workitem.NoActivity`).
- `flai/internal/harness/adapters.go` and `flai/internal/harness/harness.go`. Each has a refusal that ends "start a built-in role, plan, orchestrate, analyze", with a list that leaves verbs out. Build the list from `roles.Baseline`, in one helper that both call.
- `flai/internal/mcpserver/activity.go`. The `kind` field's description leaves out the delegate and the merger, and the tool's description leaves out the merger.
- `flai/internal/mcpserver/shared.go`. The description of `shared_paths_edit` lists who is refused and leaves roles out. The rule is every session `flai serve` starts and every sub-agent, so say that and drop the list.

Then run `make flai-reference`, which writes `docs/users/flai-reference.md` from the help.

Write `flai/cmd/role_names_test.go`. It takes the role names from `roles.Baseline`, leaving out a role that works a story as `TestTheStrategicAgentsConventionNamesEveryBaselineRole` does, and finds each part of the help by its opening words. Hold the refusals in the harness package's own test, and the two MCP descriptions in theirs.

## Done when

- [ ] Each place above names every built-in role it is about, or states the rule with no list, and the merger has its paragraph in the help of `flai guard`.
- [ ] The tests fail on the text as it was before this task, and pass on the new text.
- [ ] The tests cover these failure cases: a part that leaves out one role is reported with the part and the role's name, and a part whose opening words are no longer in the help is an error, not a pass.
- [ ] A test shows that each of the two refusals, for a role flai carries no file for, lists the verb of every baseline role.
- [ ] `docs/users/flai-reference.md` is regenerated, and `TestReferenceIsCurrent` passes.
- [ ] `flai test` passes on the changed paths.

## Notes
