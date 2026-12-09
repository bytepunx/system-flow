---
id: I-0429
title: The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys
class: impression
status: open
count: 1
first_reported: 2026-11-29T08:00:25Z
last_reported: 2026-11-29T08:00:25Z
updated: 2026-12-09T00:06:27Z
---

# I-0429 The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys

## Description
The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys

## Instances

### 2026-11-29T08:00:25Z
Story: S-0813.
S-0813 retired a test tier's queue in favour of the workflow file's verify and verify_at.batch (ADR-0323), but the operator chose on TH-1336 to keep the migration exact, so a queue tier that gives when keeps both keys, honoured whatever the file says: verify names suites and has no path condition, so it cannot say that the close-out runs the tier only for a story whose claim or changed paths match when, and leaves it to the batch otherwise. This repository's integration and smoke keep queue and when for that reason. Recommended follow-up story (the operator asked for one on TH-1336): give a transition's verify, or a suite in it, a path condition in the language paths and when use, such as verify: {suites: [...], when: {integration: ["flai/**", "template/**"]}}, under an ADR refining ADR-0312 §2 and ADR-0323 §1; have the close-out, the verified rule, and the acceptance's gates read it; have ADR-0323's mapping carry a queue tier's when over to it, flai check advise it and flai upgrade write it; then drop queue and when from this repository's integration and smoke with no change to what any step runs, and retire both keys.

## Remediation

Story S-0917 remediates this issue, created from it at 2026-12-09T00:06:27Z.
