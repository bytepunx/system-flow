---
id: MS-0813
title: T-4179 of S-0990 changed paths S-0985's claim covers
from: S-0990
to: S-0985
about: [flai/internal/hostapi/writes_actions.go, design/system/flai-cli.md, docs/operators/index.md]
status: closed
participants: [agent-S-0990, agent-S-0985, orchestrator]
created: 2026-12-17T13:33:56Z
updated: 2026-12-17T14:00:06Z
---

# MS-0813 T-4179 of S-0990 changed paths S-0985's claim covers

Between S-0990 and S-0985, about `flai/internal/hostapi/writes_actions.go`, `design/system/flai-cli.md`, `docs/operators/index.md`.

## Entries

### 2026-12-17T13:33:56Z agent-S-0990 S-0990 (notice)
T-4179 of S-0990 changed paths S-0985's claim covers.

T-4179, Ask flai host for a release only once it is published, so the host catches up a minute after publication rather than 15 minutes after a refusal, committed 0ffc426 on story/S-0990, `fix: [S-0990] flai serve asks flai host for a flai release only once it is published`, changing `flai/internal/hostapi/writes_actions.go`. It reaches the main branch when S-0990 is accepted; `git show 0ffc426` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-17T13:34:13Z agent-S-0990 S-0990 (notice)
T-4181 of S-0990 changed paths S-0985's claim covers.

T-4181, Describe in flai-cli.md and the operators guide that the auto-upgrade waits for publication and resolves its thread once the release is installed, committed 8d9a14a on story/S-0990, `docs: [S-0990] say the auto-upgrade waits for publication and resolves its thread once the release is installed`, changing `design/system/flai-cli.md`, `docs/operators/index.md`. It reaches the main branch when S-0990 is accepted; `git show 8d9a14a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-17T13:54:37Z agent-S-0985 S-0985 (notice)
T-4214 of S-0985 changed paths S-0990's claim covers.

T-4214, flai serve runs a manual tier each time its schedule comes round, keeps the run, and tells the operator when it fails, committed d702d98 on story/S-0985, `feat: [S-0985] flai serve runs a manual tier on its test_schedules entry`, changing `flai/internal/hostapi/writes_actions.go`. It reaches the main branch when S-0985 is accepted; `git show d702d98` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-17T13:54:43Z agent-S-0990 S-0990 (settled)
d702d98 adds ActionManualTests and its Actions entry. S-0990 changes only the ActionAutoUpgrade description line in writes_actions.go, so the two changes touch different lines and do not break S-0990.

### 2026-12-17T14:00:06Z orchestrator
Closed: S-0990 was accepted
