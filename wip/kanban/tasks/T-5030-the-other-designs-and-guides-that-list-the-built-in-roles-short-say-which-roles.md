---
id: T-5030
type: task
nature: remediation
title: The other designs and guides that list the built-in roles short say which roles they are about, under the same test
status: backlog
parent: S-1163
owner: alex
created: 2027-01-02T11:45:12Z
updated: 2027-01-02T11:45:12Z
transitions: []
stream: S-1163
tags: [docs]
touches: [design/system/agent-adapters.md, design/system/agent-context.md, design/system/agent-narrative.md, design/system/metrics.md, design/system/project-manifest.md, design/system/work-hierarchy.md, design/system/workflow-agents.md, docs/users/flaiover.md, docs/operators/index.md, flai/internal/roles/role_lists_test.go]
after: [T-5029]
---
# T-5030 The other designs and guides that list the built-in roles short say which roles they are about, under the same test

## Work

It waits for T-5029, since it adds its rows to the table that task writes in `flai/internal/roles/role_lists_test.go`.

I-0595 does not name these sentences. The planner's search of the repository found them, and each has the cause the issue describes. Read the code behind each before you change it, and leave one as it is when the code shows that its list is right.

- `design/system/agent-adapters.md`: "The three strategic agents are sessions of their own". `claudeCodeStrategic` in `flai/internal/harness/adapters.go` holds seven.
- `design/system/agent-context.md`: the sentence on the agents of E-0016 that work above a story and prime by role. The curator and the delegate prime so too.
- `design/system/agent-narrative.md`: the change of kind `agent`, whose list of runs on no item leaves out the assistant and the merger.
- `design/system/metrics.md`: the charge rules the baseline role files give. The assistant's and the merger's are `none`. This corrects a list and changes no metric's definition, so it needs no ADR.
- `design/system/project-manifest.md`: the sentence on whose agent never gets `image.layer`, and the one on `roles.<name>.agent`, which leaves out `roles.assistant.agent` and `assistant.agent`.
- `design/system/work-hierarchy.md`: the comment on `kind` under `strategic` in the schema, which gives three kinds.
- `design/system/workflow-agents.md`: "the four built-in roles" on the tiles of the Agents page, which `flaiover/src/lib/agents.ts` draws for five. The others have a tile as a defined role.
- `docs/users/flaiover.md`: the charts "$ / Day" and "$ / Item", whose list of strategic roles leaves out the curator and the other built-in roles.
- `docs/operators/index.md`: the row "Who gets them" on the outside folders, and the row of what OpenCode refuses. `flai/internal/harness/opencode.go` refuses every role, the assistant too, and the assistant's start takes the folders as any other does.

Use "every built-in role" with a link where a sentence holds for all, as T-5029 does. Add one row to the test's table for each sentence that still lists roles by name.

## Done when

- [ ] Each sentence above says what the code does, or the task's `## Notes` say why it was right as it stood.
- [ ] Each that still lists roles has its row in the test. The new rows fail on the documents as they were before this task, and pass on the new text.
- [ ] A document or a part that is no longer found fails the test for these rows too.
- [ ] `flai test` passes on the changed paths.

## Notes
