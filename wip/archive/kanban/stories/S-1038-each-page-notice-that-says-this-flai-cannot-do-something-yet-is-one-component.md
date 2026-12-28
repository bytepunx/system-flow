---
id: S-1038
type: story
nature: improvement
title: Each page notice that says this flai cannot do something yet is one component with an Upgrade flai button that follows the upgrade
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:57:05Z
updated: 2026-12-24T21:23:59Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:12Z
    by: alex
  - to: in-progress
    at: 2026-12-24T17:54:01Z
    by: agent-S-1038
  - to: review
    at: 2026-12-24T19:01:22Z
    by: agent-S-1038
  - to: validate
    at: 2026-12-24T21:10:20Z
    by: flai
  - to: in-progress
    at: 2026-12-24T21:10:30Z
    by: flai
  - to: review
    at: 2026-12-24T21:22:43Z
    by: agent-S-1038
  - to: validate
    at: 2026-12-24T21:23:40Z
    by: flai
  - to: done
    at: 2026-12-24T21:23:59Z
    by: alex
tags: [dashboard]
topics: [dashboard, release]
touches: [flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo.test.ts, flaiover/src/lib/server/images.ts, flaiover/src/lib/server/tests.ts, flaiover/src/lib/server/logs.ts, flaiover/src/lib/components/UpgradeNotice.svelte, flaiover/src/lib/components/UpgradeNotice.svelte.test.ts, design/components/flaiover/src/lib/components/UpgradeNotice.examples.json, flaiover/src/routes/api/design/tokens/+server.ts, flaiover/src/routes/api/design/tokens/tokens.test.ts, flaiover/src/routes/api/components/examples/+server.ts, flaiover/src/routes/api/components/examples/examples.test.ts, flaiover/src/routes/api/agent/+server.ts, flaiover/src/routes/api/agent/agent.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/routes/formulas/+page.svelte, flaiover/src/routes/formulas/formulas.svelte.test.ts, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/routes/ops/klusters/+page.svelte, flaiover/src/routes/ops/klusters/klusters.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/routes/ops/images/+page.svelte, flaiover/src/routes/ops/images/images.svelte.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/HostFlaiBanner.svelte, flaiover/src/lib/components/HostFlaiBanner.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/flaineed.test.ts, flaiover/src/lib/flaineed.ts, flaiover/src/routes/api/components/components.test.ts, flaiover/src/routes/api/images/images.test.ts, flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/api/kluster/deployments.test.ts, flaiover/src/routes/api/kluster/forward/forward.test.ts, flaiover/src/routes/api/kluster/kluster.test.ts, flaiover/src/routes/api/kluster/log/log.test.ts, flaiover/src/routes/api/log/log.test.ts, flaiover/src/routes/api/merge/merge.test.ts, flaiover/src/routes/api/tests/tests.test.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/Actions.svelte.test.ts, design/issues/I-0539-flaiover-s-write-tests-tear-the-main-checkout-s-flai-cache-serve-requests-json.md, design/issues/summary.md, flaiover/src/routes/merge/merge.svelte.test.ts, design/components/flaiover/src/lib/components/ForecastEdit.examples.json, flaiover/src/lib/components/ForecastEdit.svelte, flaiover/src/lib/components/ForecastEdit.svelte.test.ts, "flaiover/src/routes/api/items/[id]/edit/+server.ts", "flaiover/src/routes/api/items/[id]/edit/edit.test.ts", flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, flaiover/src/routes/workflow/planner/planner.svelte.test.ts, flaiover/src/routes/api/design/+server.ts, flaiover/src/routes/api/design/design.test.ts, flaiover/src/routes/api/formulas/+server.ts, flaiover/src/routes/api/formulas/formulas.test.ts, flaiover/src/lib/components/PlannerPanel.svelte.test.ts]
after: [S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4785
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 8
      work: 159
  subagents:
    - type: general-purpose
      runs: 8
      calls: 316
      cost: 12.8315
      last: 2026-12-24T18:39:15Z
    - type: verifier
      runs: 1
      calls: 16
      cost: 0.7415
      last: 2026-12-24T18:49:36Z
  models:
    - model: claude-opus-5-5
      input: 2759
      output: 301260
      cache_read: 62025254
      cache_write: 1652729
      cost: 29.2266
    - model: claude-sonnet-5-6
      input: 34
      output: 13265
      cache_read: 1855614
      cache_write: 169293
      cost: 0.7415
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 19
          cache_read: 115390
          cache_write: 17901
          cost: 0.0499
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 2h
  delivery: 2026-12-24T21:08:00Z
  basis: "Its own forecast of 2h; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241 and S-1036."
  by: flai
  at: 2026-12-24T17:52:37Z
finalized:
  by: alex
  at: 2026-12-23T04:25:23Z
---
# S-1038 Each page notice that says this flai cannot do something yet is one component with an Upgrade flai button that follows the upgrade

## Goal

About fifteen pages say "This flai cannot … yet; upgrade flai on the host", or tell the operator to run `flai self-upgrade`. Each of them shows one component instead: `UpgradeNotice.svelte`, which says what needs a newer flai and offers **Upgrade flai** through `host.upgrade`, followed by the upgrade watch to its end, as the Host page already shows it. The four copies of the server's "upgrade flai on the host" helper become one, which returns the need as data rather than as words. The charts page's `flai edit <story> --forecast-duration` becomes an edit of the forecast through `item.edit`.

This is the "upgrade" half of section C of E-0043's inventory.

## Acceptance criteria

- [x] One server helper, `lib/server/upgrade.ts`, says that a method needs a newer flai, with what it needs and the version, as data. `lib/server/repo.ts` (`upgraded()`), `lib/server/images.ts`, `lib/server/tests.ts`, and `lib/server/logs.ts` use it in place of their own copies, as do `routes/api/design/tokens`, `routes/api/components/examples`, `routes/api/agent`, and `lib/server/agent.ts`.
- [x] `UpgradeNotice.svelte` draws that need: what this flai cannot do yet, and **Upgrade flai** through `host.upgrade` while the `host` host action is on, following the upgrade to its end, then a **Reload**. With `host` off it says so, as S-1032's gate does.
- [x] Each page that says to upgrade flai on the host draws it instead: `routes/formulas`, `routes/design`, `routes/design/components`, `routes/merge/[id]`, `routes/template-upgrade`, `routes/ops/tests`, `routes/ops/klusters`, `routes/ops/deployments`, `routes/ops/images`, `routes/charts/[kind]`, and `RolePage.svelte`. `HostFlaiBanner.svelte` shows it for an older flai, and keeps `flai dashboard` and `flai serve start` for a flai that is not running, which stay in a shell.
- [x] The charts page edits a story's forecast through `item.edit` where it told the operator to run `flai edit <story> --forecast-duration`. Back-filling usage (`flai serve agent usage --all --write`) keeps its words until its own story gives it a method.
- [x] Tests cover the helper, the component, and each page, and the tests that pin the old text (`lib/server/agent.test.ts`, `HostFlaiBanner.svelte.test.ts`) are updated. `docs/users/flaiover.md` says what the notice does.

## Tasks
- T-4417 One server helper says a method needs a newer flai as data, in place of four copies of the upgrade text
- T-4418 UpgradeNotice says what this flai cannot do yet and offers Upgrade flai, followed to its end, then Reload
- T-4419 The design tokens, component examples, and agent routes return the helper's need for a newer flai in place of their own words
- T-4420 The formulas, design, merge, template upgrade, and Ops pages draw UpgradeNotice in place of upgrade flai on the host
- T-4421 The charts page, the role page, and the host banner draw UpgradeNotice, and the charts page edits a forecast through item.edit
- T-4422 The dashboard user guide says what the upgrade notice shows and what Upgrade flai does

## Notes

The epic's proposed story 4, second half. S-1037 does the host action notices.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/server/upgrade.ts`, `upgrade.test.ts` (new), `repo.ts`, `repo.test.ts`, `images.ts`, `tests.ts`, `logs.ts` | Criterion 1. Layout: the explorer found the four copies of the helper. `images.ts` and `tests.ts` have no test files; `repo.test.ts` covers the shared helper. |
| `UpgradeNotice.svelte`, its test, and its examples file (new) | Criterion 2. Design: `design/components/README.md`. |
| `routes/api/design/tokens`, `routes/api/components/examples`, `routes/api/agent`, `lib/server/agent.ts`, and their tests | Criterion 1. |
| The eleven pages, `RolePage.svelte`, `HostFlaiBanner.svelte`, and their tests (`lib/merge.test.ts` is S-1036's; the merge page has no test of its own) | Criteria 3 and 4. |
| `docs/users/flaiover.md` | Criterion 5. |
| `design/system/flaiover-dashboard.md` | Co-change, 53%. |

Not taken: `design/system/flai-cli.md` (27%) and `docs/users/flai.md` (27%), since no flai behaviour changes. No folder touch. Several pages are also changed by S-1036 and S-1037; a trial merge judges each overlap.

`after`: S-1032. This story reads its `Actions.svelte` and the `host.upgrade` follower in `lib/actions.ts`.

Figures:

- Forecast 2h, raised from `flai forecast`'s 1h33m. The work is one helper replacing four copies, one component, four routes, and twelve pages, each with a test.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T21:10:20Z: moved to validate: approved by alex at 2026-12-24T21:07:53Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-24T21:10:30Z: moved to in-progress: state job S-1038-20261224T211029Z on entering validate: the rebase stopped on conflicts in flaiover/src/lib/components/Actions.svelte: the rebase of story/S-1038 onto main stopped on conflicts in flaiover/src/lib/components/Actions.svelte, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1038.state.log
- 2026-12-24T21:23:40Z: moved to validate: approved by alex at 2026-12-24T21:23:30Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
