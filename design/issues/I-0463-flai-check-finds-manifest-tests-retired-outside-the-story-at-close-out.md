---
id: I-0463
title: "flai check finds `manifest.tests-retired` outside the story at close-out"
class: efficiency
status: closed
count: 1
first_reported: 2026-12-09T22:34:14Z
last_reported: 2026-12-09T22:34:14Z
updated: 2026-12-10T21:55:46Z
---

# I-0463 flai check finds `manifest.tests-retired` outside the story at close-out

## Description
flai check finds `manifest.tests-retired` outside the story at close-out

## Instances

### 2026-12-09T22:34:14Z
Story: S-0917.
flai check found outside the story:
`system-flow.yaml`: tests[14] (tier "integration") sets queue and when, which ADR-0359 retires: in their place, write into design/workflows/board.md these lines: on the transition from in-progress to review, verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}; on the transition from review to done by acceptance, verify: {suites: all, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}; on the state review, runs: {kluster: [deploy, checks]}; at the top level, verify_at: {batch: all, ci: all}. Then remove queue and when from the tier. Once a transition's verify gives when, flai ignores queue and when on every tier (ADR-0359 §5)
`system-flow.yaml`: tests[15] (tier "smoke") sets queue and when, which ADR-0359 retires: in their place, write into design/workflows/board.md the lines the advice on tests[14] (tier "integration") gives. Then remove queue and when from the tier. Once a transition's verify gives when, flai ignores queue and when on every tier (ADR-0359 §5)

## Remediation
Closed 2026-12-10T21:55:46Z: S-0927: `verify`'s `when` in `design/workflows/board.md` says what `queue` and `when` said on the `integration` and `smoke` tiers, which `system-flow.yaml` no longer gives (ADR-0359), so `flai check` has nothing to advise. `TestRepositoryBoardRunsIntegrationAndSmokeAsTheirKeysDid` in `flai/cmd` holds that every step runs what it ran before.
