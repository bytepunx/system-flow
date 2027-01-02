---
id: T-5039
type: task
nature: remediation
title: The design and the guides say that an older merger role file leaves a story's rebase to its agent
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:56:19Z
updated: 2027-01-02T11:56:19Z
transitions: []
stream: S-1165
tags: [cli, docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md]
after: [T-5036]
---
# T-5039 The design and the guides say that an older merger role file leaves a story's rebase to its agent

## Work

It waits for T-5036, whose ADR it describes and links. It shares no file with T-5037 and T-5038, so the three can run together.

- **`design/system/strategic-agents.md`.** In "The merger on a story's rebase merge", add the role file to what must hold under "When the merger can run", and the older file to what stalls a merge. Say what the run's `agent` event tells the story's agent. Under "The role file", replace what it says of this repository's own copy, which T-5040 brings up to the baseline. Under "Role files", add `roles.rebase-merge` to what `flai check` advises.
- **`design/system/flai-cli.md`.** In "A story's rebase merge in the sync, the jobs, and the acceptance", add the role file to what `serve.MergerCanRun` asks.
- **`docs/users/flai.md`.** Add the older role file to "When the merger cannot take it". Say there that the story's agent is told when a run ends, and what it then settles. Add `roles.rebase-merge` beside `roles.baseline` under the role files' rules and to the warnings `--strict` passes over, whose count goes up by one.
- **`docs/operators/index.md`.** In "The rebase-merge host action", say that a project whose merger role file came with an older template keeps its rebases with the story's agents until its template is upgraded, and where the reason is shown.

## Done when

- [ ] Each of the four documents says, in its own section, that the merger takes a story's rebase merge only while the role file covers one, what happens otherwise, and that a template upgrade clears it.
- [ ] The design no longer says that this repository's copy lacks `.flai-cache/worktrees/`, and the count of warnings `--strict` passes over in `docs/users/flai.md` matches its list.
- [ ] The markdown lint and `flai check --strict` pass.

## Notes
