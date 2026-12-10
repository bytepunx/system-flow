---
id: T-3838
type: task
nature: improvement
title: Record how a formula input fills a run line in an ADR, the design, the formulas README, and the users guide
status: done
parent: S-0904
owner: alex
created: 2026-12-09T05:05:51Z
updated: 2026-12-10T01:24:43Z
transitions:
  - to: ready
    at: 2026-12-10T01:15:44Z
    by: agent-S-0904
  - to: in-progress
    at: 2026-12-10T01:15:44Z
    by: agent-S-0904
  - to: done
    at: 2026-12-10T01:24:43Z
    by: agent-S-0904
stream: S-0904
tags: [flai, template, docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/workflows/formulas/README.md, template/root/design/workflows/formulas/README.md, template/CHANGELOG.md, docs/users/flai.md, design/adrs/0362-a-formula-input-s-value-fills-a-flai-or-script-step-s-run-line-as-one-shell.md, design/adrs/README.md, docs/operators/index.md]
after: [T-3836]
usage:
  source: log
  seconds: 539
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 11631
      cache_read: 2183445
      cache_write: 125602
      cost: 1.4406
---
# T-3838 Record how a formula input fills a run line in an ADR, the design, the formulas README, and the users guide

## Work

ADR-0238 §4 says an input is "filled in as text". T-3836 changes that for a step's run line, and accepted ADRs do not change. Record the change and update every place that describes how inputs are filled.

- Write a new ADR with `flai adr new` that refines ADR-0238: a value used in a `flai` or `script` step's run is filled as one POSIX shell word, bare when it is safe and single-quoted otherwise. A control character in such a value is refused. `flai check` reports a quoted use in a run line. Titles and a role step's prompt are filled as text. Say that ADR-0316 retired the `publish` formula whose `judgement` input I-0393 named, and that the cause still stands for any project formula.
- `design/system/strategic-agents.md` § Formulas (S-0421), the **Inputs.** bullet: say how a run line is filled, and link the ADR.
- `design/system/flai-cli.md`, the `flai formula run` row: add the control-character refusal and the run-line quoting to what it lists.
- `design/workflows/formulas/README.md` and its template copy, `template/root/design/workflows/formulas/README.md`: tell an author to write a use in a run line bare, never in quotes, since flai quotes the value.
- `docs/users/flai.md` § A story from a formula: say how a value reaches a step's run, and add the new refusal to the `--input` paragraph.
- `template/CHANGELOG.md`: one line under `## Unreleased` for the README's new rule.

This task waits for T-3836, whose behaviour it describes. It runs beside T-3837: they share no path.

## Done when

- The ADR is accepted and listed in the generated ADR index.
- The five documents describe the run-line fill, the refusal, and the check, each linking the ADR where it gives a reason. No line names an unstarted story.
- The design and template copies of the formulas README say the same thing above the baseline marker.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes

Drafted by the planner. The ADR's file name is not known until `flai adr new` assigns its number, so it is not in the touches; `flai task done` widens them with it and the ADR index.
