---
id: T-3803
type: task
nature: remediation
title: Record in an ADR and kluster.md that a namespace a story kept from review across a send-back does not count against kluster.agent_namespaces
status: backlog
parent: S-0896
owner: alex
created: 2026-12-09T00:32:40Z
updated: 2026-12-09T00:32:40Z
transitions: []
stream: S-0896
tags: [kluster, adr]
touches: [design/adrs/README.md, design/system/kluster.md, design/system/flai-cli.md]
---
# T-3803 Record in an ADR and kluster.md that a namespace a story kept from review across a send-back does not count against kluster.agent_namespaces

## Work

Write an ADR refining ADR-0292 §4, with the next free number, and add it to `design/adrs/README.md`. It decides the rule the story's Notes propose under `### Planning`, from I-0453's instance. A story in a state of the active kind counts against `kluster.agent_namespaces` only for a namespace it was given there. A namespace it held when it entered that state from a later state, a send-back from review by flai serve's failure or by anyone's move, is kept for rework. It does not count while it stays held, deploys in place included, and `flai kluster deployments` names it apart. A teardown and a new deploy after the send-back count as any. The record keeps `held_since`, set by the first deploy and carried by each deploy in place. Records written before it read their `started_at`. Name the alternatives set aside and why.

Then rewrite `design/system/kluster.md` to match: The limit (S-0660), the `agent_namespaces` row of the block's table, the deployments line under Commands, and the `kluster.deployments` row. Update the kluster rows of `design/system/flai-cli.md` that describe the refusal and the count. Add the ADR's file to the story's and this task's touches once it has a number.

Waits for nothing: every other task builds on this rule.

## Done when

- The ADR is written, accepted, and indexed in `design/adrs/README.md`.
- `design/system/kluster.md` and `design/system/flai-cli.md` state the rule and the deployments line's new form.
- `flai check --strict` and the markdown lint are clean.

## Notes
