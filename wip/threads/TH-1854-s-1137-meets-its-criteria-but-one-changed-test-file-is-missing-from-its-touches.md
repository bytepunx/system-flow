---
id: TH-1854
title: "S-1137 meets its criteria, but one changed test file is missing from its touches: recommend its agent adds it"
anchor:
  path: wip/kanban/stories/S-1137-the-delegate-waives-criteria-answers-permission-prompts-and-agrees-to-the.md
  item: S-1137
status: resolved
participants: [orchestrator, alex]
created: 2027-01-01T18:47:21Z
updated: 2027-01-02T00:28:15Z
---

# TH-1854 S-1137 meets its criteria, but one changed test file is missing from its touches: recommend its agent adds it

On wip/kanban/stories/S-1137-the-delegate-waives-criteria-answers-permission-prompts-and-agrees-to-the.md.

## Entries

### 2027-01-01T18:47:21Z orchestrator
**Recommended:** reply "yes" here. That sends S-1137 back to its agent, which adds one path to the story's touches and moves it to review again. I then check it and put it in the merge queue.

## What S-1137's agent is to change

Add the one path, then move the story back to review. No code changes.

```sh
flai touches S-1137 --add flai/internal/mergequeue/eligible_test.go
```

## What stops it

The preview of the acceptance gives this one blocker:

```text
story/S-1137 changes flai/internal/mergequeue/eligible_test.go, which is under none of the touches of S-1137
```

The branch's last commit, `107a27d`, changed that test file. The touches name `eligible.go` beside it, but not the test. I may accept a story only when its touches cover every file it changes (ADR-0093), and I may not change a story's touches.

## What is ready

- `flai verify` passed at the branch's head, `107a27d`.
- A fresh verifier read the diff at that commit and found all ten criteria met, with tests for their failure paths.

## The other way

Approve it yourself, with no agent run: resolve this thread without a reply, then enqueue S-1137 from the board. The touches rule binds only my acceptance.

## For your information

S-1137 changes the delegate's own role file, `design/workflows/roles/delegate.md`. No rule reserves that file for you, so I would land it as I would any other. I-0637, which the story's agent filed, records that gap. It leaves no criterion of S-1137 unmet, and a "yes" here does not ask for it to be fixed.

### 2027-01-02T00:28:15Z alex
Resolved.
