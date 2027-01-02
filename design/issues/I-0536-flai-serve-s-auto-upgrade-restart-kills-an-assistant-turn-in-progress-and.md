---
id: I-0536
title: flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-24T16:41:29Z
last_reported: 2026-12-24T16:41:29Z
updated: 2027-01-02T11:52:19Z
---

# I-0536 flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator

## Description
flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator

## Instances

### 2026-12-24T16:41:29Z
On 2026-12-24 the operator's assistant turn in conversation c-20261224T163455Z-f827cd (pid 4040607, started 16:34:55Z) was killed at 16:37:37.992Z, about three minutes into an analysis. serve.log shows the cause 255 ms earlier: at 16:37:37.737Z flai serve's auto-upgrade asked flai host to upgrade flai from 1.136.0 to 1.136.1, which installed it and restarted flai serve. The restart ended the context that waitTurn (flai/internal/serve/assistant.go) waits on, so waitTurn sent the turn's process group a terminate signal and reported stopped=true. turnEnded then called AgentRun.stopped() (flai/internal/serve/agents.go), which writes "stopped by the operator at <time>". The conversation's notice reads "The turn failed: stopped by the operator at 2026-12-24T16:37:37Z", but the operator stopped nothing, and the journal has no stop from them. Two faults: (1) the upgrade waits for the verify and kluster passes' jobs (the job drain in flai/internal/serve/upgrade.go, ADR-0320, ADR-0335 §4), but not for an assistant turn in progress, so the turn's work is lost and the operator has to ask again; (2) a stop caused by flai serve shutting down is recorded as the operator's own stop, which misleads the operator. Expected: the upgrade holds until assistant turns in progress end, as it does for jobs (or resumes the turn after the restart), and a turn cut by a shutdown or upgrade says so, naming the upgrade, never the operator.

## Remediation

Story S-1148 remediates this issue, created from it at 2027-01-02T08:59:06Z.
Closed 2027-01-02T11:52:19Z: S-1148, [ADR-0441](../adrs/0441-the-auto-upgrade-waits-for-the-assistant-s-turns-from-the-dashboard-as-it-waits.md): the auto-upgrade waits for the assistant's turns sent from the dashboard, for at most 45 minutes. No turn starts once the host is asked for the release. A turn flai serve still cuts off ends failed, and the conversation says that flai serve cut it off and for which release. Tests: `TestTheUpgradeWaitsForTheAssistantsTurns` and `TestATurnFlaiServeCutsOffSaysSo`, which fail without the fix.
