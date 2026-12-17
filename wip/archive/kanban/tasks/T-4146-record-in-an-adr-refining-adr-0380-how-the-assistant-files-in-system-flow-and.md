---
id: T-4146
type: task
nature: feature
title: Record in an ADR refining ADR-0380 how the assistant files in system-flow, and describe it in the design and the user guide
status: done
parent: S-0978
owner: alex
created: 2026-12-16T16:16:19Z
updated: 2026-12-16T22:14:44Z
transitions:
  - to: ready
    at: 2026-12-16T22:13:25Z
    by: agent-S-0978
  - to: in-progress
    at: 2026-12-16T22:13:25Z
    by: agent-S-0978
  - to: done
    at: 2026-12-16T22:14:44Z
    by: agent-S-0978
stream: S-0978
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, design/system/continuous-improvement.md, design/system/flai-cli.md, docs/users/flai.md, template/CHANGELOG.md, design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md]
after: [T-4144, T-4145]
usage:
  source: log
  seconds: 79
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2568
      output: 9788
      cache_read: 1555214
      cache_write: 95714
      cost: 1.2822
---
# T-4146 Record in an ADR refining ADR-0380 how the assistant files in system-flow, and describe it in the design and the user guide

## Work

Write the decision with `flai adr new`, refining ADR-0380, ADR-0014, and ADR-0352: what the assistant files in system-flow and what it does not, how flai finds the system-flow project on the host, that the issue stays uncommitted there until the next acceptance or story start, that the issue names the project it came from, and what the guard still refuses. Cite S-0977's ADR for what counts as friction. Weigh the alternatives the plan thread names, the MCP tool's `project` argument and the host API's `issue.new` among them.

Describe it, each in its own section, in the present tense:

- `design/system/strategic-agents.md`, under `## The assistant (S-0953)`: a section on filing in system-flow, beside `### What it does for the operator (S-0970)`. Correct the claim under `### Its role file` that the baseline test keeps all three copies equal, if T-4145 changed which copies the test compares.
- `design/system/continuous-improvement.md`: a section between `## Summary` and `## Cadence` on issues that come from another project, and the field that names that project.
- `design/system/flai-cli.md`: `--upstream` where the issue commands are described.
- `docs/users/flai.md`: under `##### What the assistant may do for you`, what the assistant files and where, and what its answer says when no system-flow project is served.
- `template/CHANGELOG.md`: one line under `## Unreleased`, since the template's role file changed.

The ADR index, `design/adrs/README.md`, is generated: `flai adr new` writes it.

Waits for T-4144 and T-4145, whose guard rule and instruction it describes.

## Done when

- [ ] An accepted ADR refining ADR-0380 records the decision, and the ADR index lists it.
- [ ] The four documents describe the behaviour, and none names a story in backlog or ready (`docs.unstarted-story`).
- [ ] `template/CHANGELOG.md` carries the line.
- [ ] `flai check --strict` and the markdown lint pass on the changed paths.

## Notes

S-0976's T-4136 writes its own section in `design/system/strategic-agents.md` and `docs/users/flai.md`. This task keeps to its own section in each.
