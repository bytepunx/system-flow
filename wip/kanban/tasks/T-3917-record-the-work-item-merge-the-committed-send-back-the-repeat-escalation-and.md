---
id: T-3917
type: task
nature: remediation
title: Record the work item merge, the committed send-back, the repeat escalation, and the verify trial in an ADR, the design, the convention, and the user docs
status: backlog
parent: S-0922
owner: alex
created: 2026-12-09T17:37:05Z
updated: 2026-12-09T17:37:05Z
transitions: []
stream: S-0922
tags: [flai, template, docs]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
after: [T-3913, T-3914, T-3915, T-3916]
---
# T-3917 Record the work item merge, the committed send-back, the repeat escalation, and the verify trial in an ADR, the design, the convention, and the user docs

## Work

Write down what the four fixes changed. It waits for T-3913, T-3914, T-3915, and T-3916, since it describes what each built, as each task's Notes say.

- Write one ADR with `flai adr new`, accepted with `flai adr accept`, refining ADR-0248 and ADR-0313: a rebase settles a work item file whose one side is only flai's move lines; a send-back on a rebase conflict commits what it wrote; a repeat on the same paths over a main with only flai's commits escalates to the operator; `flai verify`'s sync step trial-merges the branch onto main with the main checkout's pending files. `design/adrs/README.md` is generated.
- `design/system/workflow.md`: § What waits on an acceptance (S-0296), the committed send-back and the repeat; § Branches and collisions (ADR-0019), the work item merge beside the other rebase-stop merges, and the verify trial.
- `design/system/strategic-agents.md` § Accepting a story (S-0221): the send-back row says a repeat's thread stays open for the operator.
- `design/system/flai-cli.md` and `docs/users/flai.md`: `flai verify`'s sync step and `flai accept`'s send-back.
- `design/conventions/strategic-agents.md`, step 5 of Accepting a story, and its copy in `template/root/design/conventions/strategic-agents.md`: `flai serve` resolves the send-back thread once the story is back in review, unless the send-back was a repeat, which awaits the operator. Add a line to `template/CHANGELOG.md` under `## Unreleased`.
- Give each document its own sentence or list item; name no story in backlog or ready.

## Done when

- `flai check --strict` and the markdown lint pass on the changed files.
- The convention and its template copy read the same above the marker.

## Notes
