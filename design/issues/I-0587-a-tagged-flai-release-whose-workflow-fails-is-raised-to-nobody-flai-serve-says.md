---
id: I-0587
title: "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main"
class: efficiency
status: closed
count: 1
cost: 1h
first_reported: 2026-12-30T05:54:07Z
last_reported: 2026-12-30T05:54:07Z
updated: 2026-12-31T04:40:13Z
---

# I-0587 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main

## Description
A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main

## Instances

### 2026-12-30T05:54:07Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
Found by the analysis of 2026-12-30 (Finding 2), run as S-1068's analyzer step. Seven flai tags in a row failed their release workflow over four days, on tests with no git identity (I-0558). ADR-0392 has flai serve ask for a release only once it is published, so an unpublished tag is silence by design, and nothing reads the release workflow's result or tells the operator a tag has waited. The host stayed on 1.136.1 while main gained the evidence field, and the validating lane then held for 3h31m and sent three stories back with the older flai (I-0574, I-0575, I-0566). A remedy: when a flai tag in the project's history has had no published release for longer than a set time, flai serve opens one thread to the operator naming the tag and, with the forge host action on, the workflow run that failed.

## Impact
git tags flai/v1.136.2 (2026-12-24T17:54Z) to flai/v1.136.8 (2026-12-29T06:20Z) had no published release when the host next upgraded; cause I-0558 (closed by S-1076). Journal serve.upgrade: the host ran flai 1.136.1 from 2026-12-24T16:37:19Z to 2026-12-29T07:30:52Z (4d14h53m); its failed entries name a DNS failure, "network is unreachable", and at 2026-12-28T18:32:24Z "has no published release tagged flai/v1.136.2". lane.hold 2026-12-29T02:26:15Z to 05:57:56Z (3h31m41s, TH-1689, item.unknown-field on the evidence field); lane.sent_back at suite:integration for S-1057, S-1065, S-1076 on 2026-12-29T06:20Z to 06:55Z (I-0574, I-0575, 30m each).

- time_lost_per_cycle: 1h

## Remediation

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1098 remediates this issue, created from it at 2026-12-30T12:33:03Z.
Closed 2026-12-31T04:40:13Z: S-1098 fixed it. Once a tagged flai release has stayed unpublished for an hour, flai serve opens one thread to the operator, naming the tag and linking its workflow run, and resolves it once a release at or above it is published or running (ADR-0421). TestAReleaseNeverPublishedIsRaisedToTheOperator reproduces the cause, with auto-upgrade on and off.
