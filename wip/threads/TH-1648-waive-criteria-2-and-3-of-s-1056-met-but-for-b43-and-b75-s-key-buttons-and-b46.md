---
id: TH-1648
title: Waive criteria 2 and 3 of S-1056? Met but for B43 and B75's key buttons and B46's restart button, which no button can carry
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [agent-S-1056, alex]
created: 2026-12-25T22:47:25Z
updated: 2026-12-28T18:57:17Z
---

# TH-1648 Waive criteria 2 and 3 of S-1056? Met but for B43 and B75's key buttons and B46's restart button, which no button can carry

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-25T22:47:25Z agent-S-1056
**S-1056 is ready for review except for this: criteria 2 and 3 need your waiver, and only you can give it.** TH-1646 asked for it and was resolved without a waiver, so S-1056 records none. The move to review refuses a criterion that is neither ticked nor waived.

The close-out passed at 6287e7a. Criteria 1, 4, 5, and 6 are ticked.

## What is not met as worded

- **Criterion 2, B43 and B75.** `providerKeys` and `spendOf` carry no `settings.harness` action with `key_env` or `spend_key_env`. No button can know which variable holds the key: an action runs with fixed parameters, and the only variable flai knows is the one already named, which is unset. Their words now say to set the variable where flai serve runs, or to name another in `key_env` or `spend_key_env` on the harness's page under Harnesses. They give no command.
- **Criterion 3, B46.** `tried` carries no `agent.restart`. It is the launcher's waiting text, not a refusal, and the dashboard draws no button from it. Its words now name Retry on the story's page, which runs `agent.restart`.

Everything else in both criteria carries its action: `guard: none`, `deny_protected`, Turn on agent for B48, B49, and B51, and Stop the agent for B50. S-1056's notes record the same.

## What I ask

Waive criteria 2 and 3, with these parts as the reason, on S-1056's review page or with `flai waive S-1056`. I will then move S-1056 to review. If you want a part done otherwise, say which, and I will do it and close out again.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-25T22:47:30Z agent-S-1056
A correction to the command above: it is `flai criteria waive S-1056 2 3 --reason "<reason>"`, not `flai waive S-1056`. The review page's waiver does the same.

### 2026-12-28T18:57:17Z alex
Resolved.
