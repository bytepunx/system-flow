---
id: T-4704
type: task
nature: remediation
title: The design and the guides say where an agent's refused option is stopped and how the operator learns of it, and I-0586 is closed
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:38:24Z
updated: 2026-12-30T15:13:51Z
transitions:
  - to: ready
    at: 2026-12-30T15:12:18Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T15:12:19Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T15:13:51Z
    by: agent-S-1091
stream: S-1091
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/project-manifest.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/settings.md, design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/summary.md, design/system/flaiover-dashboard.md]
after: [T-4700, T-4701, T-4703]
usage:
  source: log
  seconds: 92
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 10
      output: 710
      cache_read: 82689
      cache_write: 10311
      cost: 0.0896
---
# T-4704 The design and the guides say where an agent's refused option is stopped and how the operator learns of it, and I-0586 is closed

## Work

Waits for T-4700, T-4701, and T-4703, whose behaviour it describes, and through T-4703 for T-4702.

- `design/system/flai-cli.md`: a section of its own on the refusal at each write, the check's advice, and the thread, linking the ADR. Keep the text out of the command table's rows, which other open stories edit (D-0734).
- `design/system/project-manifest.md`: in the entry on `agent`, an option the harness refuses is refused where it is set.
- `design/system/strategic-agents.md`: a strategic agent that cannot be started is named on one thread to the operator.
- `docs/users/flai.md` § Who works a story: its agent: which writes refuse an option, and how a story made with a refused one is put right. The section says today that flai passes the options on without reading them, which is then wrong.
- `docs/users/flaiover.md`: the story editor's control for a sub-agent role's options.
- `docs/operators/index.md`: the thread, what it names, and what to do about each line.
- `docs/operators/settings.md`: the rows `agent.config.<name>` and `agent.roles.<name>.config.<name>`, and those of the strategic agents, say that an option the harness does not take is refused when it is set.

Then close the issue with `flai issue close I-0586 --reason "<what fixed it>"`, naming the ADR, the tasks, and their commits. The command writes the issue's file and `design/issues/summary.md`.

## Done when

- Each document above says what was built, in the present tense, and none says that a refused option is taken or that flai does not read the options.
- `TestSettingsIndex` and the markdown lint pass.
- I-0586 is closed with a reason that names what fixed each of its three parts.
- `flai check --strict` is clean for the story.

## Notes
