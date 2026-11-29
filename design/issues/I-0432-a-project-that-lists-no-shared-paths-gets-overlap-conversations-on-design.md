---
id: I-0432
title: A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent
class: efficiency
status: closed
count: 1
cost: 6m
first_reported: 2026-11-29T08:09:16Z
last_reported: 2026-11-29T08:09:16Z
updated: 2026-11-29T09:29:21Z
---

# I-0432 A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent

## Description
A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent

## Instances

### 2026-11-29T08:09:16Z
Transferred from the authstar project (bytepunx/authstar) at the operator's request on 2026-11-29, where it was I-0020 (draft story S-0050), I-0022 (S-0051), and I-0034 (S-0041).

What happens: recording or bumping an issue with --commit widens the story's claim to the issue's file and to design/issues/summary.md. Every other open story that recorded an issue claims summary.md too. flai then opens a conversation asking which story changes the path first, and flai serve restarts the other story's agent to answer. Every answer is the same: the file is generated, or the bump is additive, and flai's own rebase merges it (ADR-0098, ADR-0126). Agents are also woken to read a message the sender already settled.

authstar's system-flow.yaml has no claims.shared, and system-flow's own lists design/issues and design/adrs, which is why system-flow does not see this. So a project meets it by default until its operator learns to add the paths.

Instances in authstar: 2026-11-09 and 2026-11-10, S-0008 (seven messages answered alike, on summary.md); 2026-11-10, S-0007 (restarted for each other story that recorded an issue); 2026-11-14 and 2026-11-15, S-0014 (woken by S-0021, S-0022, S-0023, and S-0018 over I-0010 and I-0019, and held two ready stories until it shared the path); 2026-11-27, again on summary.md.

Recommended, for the story to settle: flai never raises an overlap, a hold, or a conversation on design/issues/summary.md, which it regenerates, nor on an issue file two stories only add instances to, whatever claims.shared says; or the template's manifest ships design/issues and design/adrs in claims.shared and flai check advises a project that lacks them. And a settled message wakes no agent.

## Impact
Eight recorded occurrences in the authstar project between 2026-11-09 and 2026-11-27, 5m to 10m each, and each stands for several woken agents: one story's agent answered seven such messages with the same reply

- time_lost_per_cycle: 30m

## Remediation

Story S-0863 remediates this issue, created from it at 2026-11-29T08:09:18Z.
Closed 2026-11-29T09:29:21Z: S-0863, ADR-0334: Repo.SharedClaims adds flai's built-in shared set, the design folder's issues folder and the ADR index, after the manifest's claims.shared, so a project that lists no shared paths gets no hold, wip.overlap, grown-claim message, held-story ask, or acceptance notice on design/issues/summary.md, an issue file, or design/adrs/README.md; and flai task done's change notice leaves out the issues folder's files, so an issue bump tells no other story. A settled message still shows in wait_for_events (ADR-0154 §2) and starts no agent.
