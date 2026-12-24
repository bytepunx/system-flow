---
id: I-0526
title: design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-24T04:21:20Z
last_reported: 2026-12-24T04:21:20Z
updated: 2026-12-24T04:21:25Z
---

# I-0526 design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist

## Description
design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist

## Instances

### 2026-12-24T04:21:20Z
Story: S-1030.
TH-1606: the subsection `Actions a message carries (ADR-0402)` S-1030 added to design/system/flai-cli.md (line ~838) describes `flai/internal/actions`, the host API's `host_action` and `enabled`, `run.status`, and the `run` notification in the present tense. None is built, and design/system describes the current system. Recommended: word it as what ADR-0402 decides and leave the description of the built thing to the E-0043 stories that build it (S-1031 adds actions and their status), or remove it until then. Also set ADR-0402's topics with `flai adr topics` (it has none) so that packs select it. The operator asked on TH-1615 for a story for this gap rather than more work on S-1030.

## Remediation

Story S-1060 remediates this issue, created from it at 2026-12-24T04:21:25Z.
