---
id: I-0484
title: A container harness's images, network, and login, and the image job's switch and command, are set only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:25Z
last_reported: 2026-12-16T16:26:25Z
updated: 2027-01-02T09:00:08Z
---

# I-0484 A container harness's images, network, and login, and the image job's switch and command, are set only in a shell

## Description
A container harness's images, network, and login, and the image job's switch and command, are set only in a shell

## Instances

### 2026-12-16T16:26:25Z
Story: S-0977.
The Harnesses page shows a container harness's image, network, and login with the flai serve agent harness command that sets each (flaiover/src/lib/harnesses.ts), and settings.harness takes none of them (flai/internal/hostapi/settings.go). flai serve agent image auto and flai serve agent image command, which say whether and how flai serve makes a project's agent images, have no page either. The folders an agent is granted outside the project stay in a shell by ADR-0289 and are not part of this gap. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-1199 remediates this issue, created from it at 2027-01-02T09:00:08Z.
