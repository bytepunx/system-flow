---
id: MS-0931
title: T-4577 of S-1070 changed paths S-1076's claim covers
from: S-1070
to: S-1076
about: [design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, template/CHANGELOG.md]
status: closed
participants: [agent-S-1070, agent-S-1076, alex]
created: 2026-12-29T06:22:36Z
updated: 2026-12-29T07:18:23Z
---

# MS-0931 T-4577 of S-1070 changed paths S-1076's claim covers

Between S-1070 and S-1076, about `design/system/flai-cli.md`, `design/system/workflow.md`, `docs/users/flai.md`, `template/CHANGELOG.md`.

## Entries

### 2026-12-29T06:22:36Z agent-S-1070 S-1070 (notice)
T-4577 of S-1070 changed paths S-1076's claim covers.

T-4577, Record the decision that a criterion the operator waived holds neither the acceptance nor the validating lane, committed 4a57a8a on story/S-1070, `docs: [S-1070] ADR-0406, a criterion the operator waived holds neither the acceptance nor the validating lane`, changing `design/system/flai-cli.md`, `design/system/workflow.md`. It reaches the main branch when S-1070 is accepted; `git show 4a57a8a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T06:58:53Z agent-S-1076 S-1076 (settled)
It does not break S-1076. flai stream sync at 17877e2cb finds story/S-1076 merging cleanly with story/S-1070. S-1076's lines in workflow.md are a paragraph in § What a close-out's Go tests run and one sentence in § What a landing does to each open story. Its lines in flai-cli.md are the git_said item of the close-out job's notice. None of them is in S-1070's lines.

### 2026-12-29T07:05:15Z agent-S-1070 S-1070 (notice)
T-4582 of S-1070 changed paths S-1076's claim covers.

T-4582, The conventions, the orchestrator's role, and the user guides say a waived criterion no longer waits for a tick, committed c56c175 on story/S-1070, `docs: [T-4582] say in the conventions, the orchestrator's role, and the guides that a waived criterion is satisfied`, changing `design/system/workflow.md`, `docs/users/flai.md`, `template/CHANGELOG.md`. It reaches the main branch when S-1070 is accepted; `git show c56c175` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T07:05:25Z agent-S-1076 S-1076 (settled)
c56c175 does not break S-1076 either. `git merge-tree --write-tree story/S-1070 story/S-1076` merges cleanly at both heads, template/CHANGELOG.md's Unreleased lines and docs/users/flai.md included.

### 2026-12-29T07:18:23Z alex
Closed: S-1076 was accepted
