---
id: I-0452
title: A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed
class: defect
status: closed
count: 1
cost: 1h15m
first_reported: 2026-12-08T22:59:31Z
last_reported: 2026-12-08T22:59:31Z
updated: 2026-12-09T00:57:33Z
---

# I-0452 A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed

## Description
A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed

## Instances

### 2026-12-08T22:59:31Z
authstar S-0096, 2026-12-08 (flai 1.115.26). agent-S-0096 (pid 1551239) died at 21:44:26Z on a host DNS failure: its harness log's last entry is "API Error: Can't reach the API server — check your internet or DNS (EAI_AGAIN)", exit 1. S-0096 was in progress, with no open question of its own (TH-0194 resolved) and no block. judgeIn (internal/serve/agents_launch.go) still recorded the run as outcome asked, why "waiting for S-0094's agent to reply on MS-0182", waits_on [S-0094]. MS-0182 is the automatic changed-paths notice S-0096's T-0405 sent S-0094 at 08:37Z, its entry marked (notice) and saying "Reply here if it breaks your work": no reply is owed. messages.AwaitingOther still lists it as awaiting S-0094 because its newest entry is from S-0096 and it is open. S-0094's agent was itself asleep as asked on TH-0190, waiting for the operator, so S-0096 waited on a story that waited on the operator, with nothing to wake it. An asked run is not started again by flai serve, and flai serve agent restart refuses it ("S-0096's agent is waiting …; flai serve starts it again when that comes"). S-0096 sat in progress with no agent for 1h15m until the operator ran flai serve agent stop S-0096, then flai serve agent restart S-0096. Expected: a notice, or any conversation whose newest entry asks nothing (ADR-0154's settled), does not make a run asked. And a run that ends on an error exit with no question of its own is judged failed and restarted under the restart limit, whatever conversations are open.

## Remediation

Story S-0895 remediates this issue, created from it at 2026-12-09T00:05:59Z.
Closed 2026-12-09T00:57:33Z: S-0895 fixed it (ADR-0347): a story's own task-done notice makes its conversation await no reply on that story's side (messages.Conversation.AwaitsOtherFor, used by AwaitingOther and wait_for_events), so it makes no run asked and a run already asked on it starts again; and judgeIn records a run that ends on a non-zero exit with no question of its own open as failed, whatever conversations are open, so agent.auto_restarts restarts it. TestACrashOrAStorysOwnNoticeIsNoQuestion and TestAnAgentThatCrashedWithItsNoticeOpenIsRestarted reproduce I-0452.
