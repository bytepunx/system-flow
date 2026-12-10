---
id: T-3880
type: task
nature: improvement
title: Carry a queue tier's when over to verify's when in the mapping, the check's advice, and the upgrade, and ignore queue and when once the file decides
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:37Z
updated: 2026-12-09T22:26:06Z
transitions:
  - to: ready
    at: 2026-12-09T21:55:09Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:55:09Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T22:26:06Z
    by: agent-S-0917
stream: S-0917
tags: [flai]
touches: [flai/internal/workflow/migrate.go, flai/internal/workflow/migrate_test.go, flai/internal/check/check_layout.go, flai/internal/check/tests_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/verify/manifest.go, flai/internal/verify/manifest_test.go, flai/internal/verify/select_test.go, flai/cmd/accept_queue_tiers_test.go]
after: [T-3871]
usage:
  source: log
  seconds: 1857
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 470
      output: 56677
      cache_read: 7707894
      cache_write: 557107
      cost: 5.7161
---
# T-3880 Carry a queue tier's when over to verify's when in the mapping, the check's advice, and the upgrade, and ignore queue and when once the file decides

## Work

It waits for T-3871, which gives `workflow.Verify` its `when`. It runs beside T-3874 and T-3878, whose files it does not touch.

- `workflow.MigrateQueueKeys` maps a `queue` tier that gives `when` too: its suite stays in the move to review's `verify`, and its `when` becomes that suite's entry in `verify.when`, the union where several tiers of one suite give one. `Lines` and `Apply` write the whole `verify` mapping, since `replaceValue` rewrites one value only.
- `flai check`'s `manifest.tests-retired`, `retiredQueueKeys` in `check_layout.go`, advises every tier that sets `queue`, with or without `when`, giving the lines to write while the keys are honoured, and saying flai ignores them once the file decides.
- `flai upgrade` writes the mapped `verify.when` into the workflow file it adds (`migrated` in `upgrade.go`), and its note says so.
- `verify.CheckoutTiersFor` clears `queue` and `when` on every tier once the file decides, not only `queue` without `when`. `queue_tiers` then judges nothing for such a project. Update `TestCheckoutTiersIgnoreQueueWithoutWhenOnceTheWorkflowFileNamesSuites` in `select_test.go` and `accept_queue_tiers_test.go` to say so.
- Tests: a manifest whose `integration` and `smoke` give `queue: true` and `when: ["flai/**", "template/**"]` maps to `verify: {suites: all, severity: warn, when: {integration: [...], smoke: [...]}}`, and the check and the upgrade give those lines. `TestQueueTiersWithWhenAreNotAdvised` becomes a test that they are.

## Done when

- The mapping, check, upgrade, and `CheckoutTiersFor` tests above pass in `migrate_test.go`, `tests_test.go`, `upgrade_test.go`, `manifest_test.go`, and `select_test.go`.
- A project whose file gives none of ADR-0312's keys still honours `queue` and `when` as before.
- `flai test` passes on the changed paths.

## Notes
