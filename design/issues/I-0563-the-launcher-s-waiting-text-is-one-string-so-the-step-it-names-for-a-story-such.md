---
id: I-0563
title: The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-28T23:33:43Z
last_reported: 2026-12-28T23:33:43Z
updated: 2026-12-29T09:01:44Z
---

# I-0563 The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button

## Description
The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button

## Instances

### 2026-12-28T23:33:43Z
Story: S-1056.
S-1056's criterion 3 asked that `tried` in `flai/internal/serve/agents_launch.go` (B46) carry `agent.restart`. `tried` is not a refusal. It is the launcher's reason a ready story was not started, joined with the others into `AgentState.Waiting`, one string the story page splits on "; ". No action can travel with it, so S-1056 changed its words to name Retry on the story's page, and the operator waived the part. A failed held start's error (`heldOrphan`) has the same limit: the run records only words.

## Remediation

Keep the launcher's waiting reasons per story, each with the actions it names, in `AgentState` (`flai/internal/serve/agents_state.go`), beside the joined `Waiting` string old readers use. Have `agents.status` serve them, and have the story page draw a story's reason through Refusal or Actions. Then `tried` (B46) carries `actions.RestartAgent(story)`. Do the same for a failed run's recorded error, so that `heldOrphan`'s carries it too.

Story S-1072 remediates this issue, created from it at 2026-12-28T23:35:27Z.
Closed 2026-12-29T09:01:44Z: S-1072: agents.json keeps each waiting reason in `waits`, with its stories and the actions its words name, beside the joined `waiting`, and a failed start's run keeps the actions its error carries. `agent.status` serves both with `host_action` and `enabled`, and the story's page and the board's notice draw them as buttons, so `tried` (B46) and `heldOrphan` carry Restart the agent.
