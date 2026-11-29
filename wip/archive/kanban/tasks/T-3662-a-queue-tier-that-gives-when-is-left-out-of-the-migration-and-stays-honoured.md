---
id: T-3662
type: task
nature: feature
title: A queue tier that gives when is left out of the migration and stays honoured beside a workflow file, as the operator decided on TH-1336
status: done
parent: S-0813
owner: alex
created: 2026-11-29T07:36:38Z
updated: 2026-11-29T07:59:42Z
transitions:
  - to: ready
    at: 2026-11-29T07:36:39Z
    by: agent-S-0813
  - to: in-progress
    at: 2026-11-29T07:36:39Z
    by: agent-S-0813
  - to: done
    at: 2026-11-29T07:59:42Z
    by: agent-S-0813
stream: S-0813
tags: []
touches: [design/adrs/0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md, flai/internal/verify/manifest.go, flai/internal/verify/select_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/check/check_layout.go, flai/internal/check/tests_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/system/workflow.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/operators/settings.md, docs/users/flai.md, design/conventions/tooling.md, design/conventions/code-quality.md, design/workflows/README.md, scripts/close-out.sh, template/root/scripts/close-out.sh, template/CHANGELOG.md, design/adrs/README.md, docs/operators/index.md, flai/internal/workflow/migrate.go, flai/internal/workflow/migrate_test.go]
usage:
  source: log
  seconds: 1383
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 126
      output: 35682
      cache_read: 18005979
      cache_write: 587429
      cost: 8.6408
---
# T-3662 A queue tier that gives when is left out of the migration and stays honoured beside a workflow file, as the operator decided on TH-1336

## Work

The operator answered TH-1336: keep it exact. A queue tier that gives `when` is left out of the migration: it keeps `queue` and `when`, honoured as ADR-0174 and ADR-0233 say whatever the workflow file says, until a path condition on `verify` can stand in for `when` (a follow-up story). Amend ADR-0323 in place (D-0591); have CheckoutTiers clear only the queue tiers without when once the file names suites; keep queue_tiers for the tiers still honoured; advise and upgrade only for queue tiers without when; restore this repository's queue and when on integration and smoke beside its workflow file; and make the design, the guides, the scripts' comments, and the changelog say so.

## Done when

- No step in this repository runs anything it did not run before S-0813, and its integration and smoke keep queue and when.
- A queue tier with when keeps both honoured beside a workflow file that names suites; one without when is ignored there, as before.
- flai check advises, and flai upgrade writes, only for queue tiers without when.
- The docs and ADR-0323 say so; flai test on the changed paths passes.

## Notes

- Written after S-0813's other tasks closed, for TH-1336's answer.
