---
id: T-4092
type: task
nature: improvement
title: The conventions, the design, the users' guide, and the template changelog say a started story takes no cost of delay question
status: done
parent: S-0962
owner: alex
created: 2026-12-14T20:38:14Z
updated: 2026-12-14T21:46:27Z
transitions:
  - to: ready
    at: 2026-12-14T21:41:17Z
    by: system-flow
  - to: in-progress
    at: 2026-12-14T21:41:17Z
    by: system-flow
  - to: done
    at: 2026-12-14T21:46:27Z
    by: agent-S-0962
stream: S-0962
tags: [template]
touches: [design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/strategic-agents.md, docs/users/flai.md, template/CHANGELOG.md]
after: [T-4090, T-4091]
usage:
  source: log
  seconds: 310
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 48
      output: 369
      cache_read: 1900544
      cache_write: 63309
      cost: 0.7878
---
# T-4092 The conventions, the design, the users' guide, and the template changelog say a started story takes no cost of delay question

## Work

Say in the documents what T-4090 and T-4091 made true, in the words they settled on.

- `design/conventions/strategic-agents.md` and its template copy, `template/root/design/conventions/strategic-agents.md`, kept in step. Under "As the planner", the cost of delay enrichment asks for an input only while the story is in the backlog or ready. Under "As the orchestrator", the `plan_backlog_stories` rule resolves a story planner's cost of delay question on a story that has left ready, setting nothing. Under "Asking the operator", the rule never to guess past a missing input gains the same exception.
- `design/system/strategic-agents.md`: "Cost of delay" gains the refusal for a story that has left ready. In "A story planner's threads (S-0328)", the table row "Asks for a cost of delay input" gains what the orchestrator does when the story has left ready. In "What it is told" under the planner, the baseline start prompt's summary gains the exception.
- `docs/users/flai.md`: the `flai cod` paragraph says what it answers for a story in progress or in review.
- `template/CHANGELOG.md`: one line under `## Unreleased` for the role files' and the convention's change.

If the story's agent judges the change a decision worth recording, write an ADR with `flai adr new` here and link it from the design section; `flai task done` widens the touches with it.

Waits for T-4090 and T-4091: it describes the refusal's words and the role files' rule they write.

## Done when

- The two conventions agree with each other and with the role files.
- `design/system/strategic-agents.md` and `docs/users/flai.md` describe the `flai cod` refusal and the planner's and orchestrator's rule as built.
- `template/CHANGELOG.md` names the change.
- The markdown lint and `flai check --strict` pass on the changed files.

## Notes
