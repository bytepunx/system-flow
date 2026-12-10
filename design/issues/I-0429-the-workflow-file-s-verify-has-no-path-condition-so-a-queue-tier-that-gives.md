---
id: I-0429
title: The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys
class: impression
status: closed
count: 1
first_reported: 2026-11-29T08:00:25Z
last_reported: 2026-11-29T08:00:25Z
updated: 2026-12-10T20:36:06Z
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
Closed 2026-12-10T20:36:06Z: S-0917 fixed it. A transition's `verify` now gives `when`, path patterns per suite, so the workflow file says what a `queue` tier's `when` said (ADR-0359). The close-out, the `verified` rule, the acceptance's gates, and the merge queue's eligibility read it. ADR-0323's mapping carries a `queue` tier's `when` over to it, `flai check` advises it, `flai upgrade` writes it, and once a project's file gives it, `queue` and `when` are ignored on every tier. `TestVerifyRunsASuiteVerifysWhenNamesOnlyForAStoryItMatches`, in `flai/internal/verify/story_test.go` and `flai/cmd/verify_test.go`, reproduces the issue. S-0927 moves this repository's own `integration` and `smoke` over, once a flai that reads `verify.when` is installed.
