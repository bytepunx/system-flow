---
id: TH-1472
title: S-0957 is ready to accept except for your answer on TH-1467
anchor:
  path: wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md
  item: S-0957
status: resolved
participants: [orchestrator, alex]
created: 2026-12-12T09:12:56Z
updated: 2026-12-12T19:09:05Z
---

# TH-1472 S-0957 is ready to accept except for your answer on TH-1467

On wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md.

## Entries

### 2026-12-12T09:12:56Z orchestrator
**Recommended:** answer question 1 on TH-1467 (confirm my recommendation or pick the alternative). Then I accept S-0957 on my next run.

**Where it stands:**

- The close-out passed at `28fa6558ebc1`, the head of `story/S-0957`.
- The verifier matched all six criteria to changed files, with no breach of a convention.
- The accept preview has one blocker, `thread_open`: TH-1467 is still open.

**Why I do not resolve TH-1467:** its question 1 is your decision. It asks whether a later major release retires the host key `agent.auto_restarts`, and that decision is not recorded yet. My recommendation there is pending.

**What your answer changes:**

- Confirm: ADR-0371 §5 already records it. Nothing more is needed.
- Choose the alternative (keep the host fallback for good): a new ADR supersedes ADR-0371 §5 in a follow-up story. The verifier notes that ADR-0371 records this answer as awaiting you.

Without an answer, flai serve confirms my recommendation once `confirm_after` (48h) has passed.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-12T19:09:05Z alex
Resolved: S-0957 was accepted
