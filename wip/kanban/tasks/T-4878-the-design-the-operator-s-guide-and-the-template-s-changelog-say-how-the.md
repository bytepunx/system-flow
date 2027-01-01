---
id: T-4878
type: task
nature: feature
title: The design, the operator's guide, and the template's changelog say how the delegate starts, what it may do, and how to turn it on
status: backlog
parent: S-1134
owner: alex
created: 2027-01-01T01:49:40Z
updated: 2027-01-01T01:57:26Z
transitions: []
stream: S-1134
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/conventions.md, design/system/workflow-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, template/root/wip/agents/README.md]
after: [T-4875, T-4876, T-4877]
---
# T-4878 The design, the operator's guide, and the template's changelog say how the delegate starts, what it may do, and how to turn it on

## Work

Write what was built. It waits for the guard, `flai serve`, and the dashboard, since it describes what they do.

- `design/system/strategic-agents.md`, the section on the delegate: replace "How the delegate starts" with how it runs as built. Cover its role file, its host action, its trigger and wait, its queue, its schedule, its guard, its run and how it ends, and what happens to its threads when a start or a run fails. In "The delegate's settings", write the part on its agent settings. Leave the rest of the section, which the other stories of the epic write, and the sentence that the section describes no running code is changed to say which part runs.
- `design/system/conventions.md`, `workflow-agents.md`, and `flai-cli.md`: where they list the built-in roles, the host actions, or what `flai guard` and `flai serve` hold and start, name the delegate.
- `docs/operators/index.md`: how to turn the delegate on and off, how to give it a model of its own, what a run costs and where that shows, and that it reads and logs and decides nothing.
- `docs/users/flai.md`: the count of built-in roles, the delegate's trigger and condition, and its settings.
- `template/CHANGELOG.md` under `Unreleased`: the seventh role file, its host action, off by default, and that it needs the flai release that carries S-1134.
- `template/root/wip/agents/README.md`: `delegate.md` among the activity documents.

Name no story still to come as the one that adds something.

## Done when

- Each document says what the code does, checked against it, and no list of the built-in roles in the design or the docs leaves the delegate out.
- The operator's guide takes a reader from the host action off to a run in the activity log, and says what they see when a start or a run fails.
- `flai check --strict` and the markdown lint pass.

## Notes
