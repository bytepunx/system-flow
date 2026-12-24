---
id: I-0524
title: E-0043's inventory misses places that tell the operator or an agent to type a command
class: defect
status: closed
count: 1
cost: 30m
first_reported: 2026-12-24T04:21:12Z
last_reported: 2026-12-24T04:21:12Z
updated: 2026-12-24T16:24:27Z
---

# I-0524 E-0043's inventory misses places that tell the operator or an agent to type a command

## Description
E-0043's inventory misses places that tell the operator or an agent to type a command

## Instances

### 2026-12-24T04:21:12Z
Story: S-1030.
TH-1606 (orchestrator's review of S-1030) found places that tell a reader to type a command with no row in design/system/flaiover-dashboard.md § Actions a message carries (E-0043): flaiover/src/lib/components/SettingsPanel.svelte 802–803 (`flai serve start`); flai/internal/preview/accept.go 863 VerifyBehindMainBlocker (`flai verify <id> --job`) and 1556 (`flai stream open`); flai/internal/workitem/rules.go 286 (`flai stream answer`) and 449 (`flai verify`); flai/internal/verify/story.go 448 and 1385 (`flai stream open`). A partial sweep from S-1030 found more: flaiover storyagents.ts 46 and 91, settings.ts 146–147 (checks move/clear), server/auth.ts 39; flai/internal harness/{container,harness,adapters,opencode,probe}.go, config/config.go (agent, harness, notify, forge token-env, checks, mcp bind refusals), guard/*.go, check/*.go (image.go, gitcompat.go, activity.go, check_roles.go), agentimage/*.go, autostart/*.go, buildinfo.go 97, assistant/store.go, designsystem/{css,proposals}.go, docedit.go, forge/github.go, formulas.go, inbox/events.go, adrindex.go, digest. The sweep did not reach flai/cmd or flai/internal hostapi, images, import, kluster, manifest, mcpserver, mergequeue, pending, pilot, release, roles, selfupgrade, serve, sendback. Recommended: sweep every non-test file of flai/ and flaiover/src for text that tells a reader to type a command, add a row for each miss with its audience, and give each a Place as TH-1582 settled (existing E-0043 story, new method story, words kept for an agent's own step, the shell with its ADR, or a gap under an open issue); record an issue for a step none of those fits. Also: A19 and B76 have a Place but no group on TH-1582 names them; confirm them. The operator asked on TH-1615 for a story for this gap rather than more work on S-1030.

## Remediation

Story S-1058 remediates this issue, created from it at 2026-12-24T04:21:23Z.
Closed 2026-12-24T16:24:27Z: S-1058 swept every non-test file of flai/ and flaiover/src and added each miss to design/system/flaiover-dashboard.md § Actions a message carries (E-0043): A33–A38, B101–B166, and C60–C64, with the places checked in table D, the misses this issue names among them. Their Places, with A19's (S-1034) and B76's (S-1035), were settled on TH-1620. The operators guide's shell list gained docker start (a step that needs root) and the four steps no Place fits, recorded as I-0532–I-0535.
