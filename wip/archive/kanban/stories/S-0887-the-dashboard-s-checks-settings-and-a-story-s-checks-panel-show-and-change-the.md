---
id: S-0887
type: story
nature: improvement
title: The dashboard's checks settings and a story's checks panel show and change the project's own checks, timeout, and run
status: done
parent: E-0037
owner: alex
created: 2026-12-08T03:14:16Z
updated: 2026-12-08T07:08:21Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:17Z
    by: alex
  - to: in-progress
    at: 2026-12-08T06:52:59Z
    by: agent-S-0887
  - to: review
    at: 2026-12-08T07:07:06Z
    by: agent-S-0887
  - to: done
    at: 2026-12-08T07:08:21Z
    by: orchestrator
tags: [flaiover]
topics: [checks, dashboard]
touches: [flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/routes/api/settings/+server.ts, flaiover/src/routes/api/settings/settings.test.ts, flaiover/src/lib/server/writes.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/api/items/[id]/checks/checks.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md, "flaiover/src/routes/api/items/[id]/checks/+server.ts"]
after: [S-0884, S-0885]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 873
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 4
      work: 42
  models:
    - model: claude-opus-5-5
      input: 262
      output: 78299
      cache_read: 19253787
      cache_write: 540431
      cost: 8.9368
  strategic:
    - kind: orchestrator
      seconds: 87
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 238
          cache_read: 822948
          cache_write: 147202
          cost: 0.3211
        - model: claude-sonnet-5-5
          input: 8
          output: 63
          cache_read: 75397
          cache_write: 38578
          cost: 0.095
forecast:
  duration: 1h30m
  delivery: 2026-12-08T09:02:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 3, behind S-0886."
  by: flai
  at: 2026-12-08T06:52:40Z
finalized:
  by: alex
  at: 2026-12-08T03:43:02Z
---
# S-0887 The dashboard's checks settings and a story's checks panel show and change the project's own checks, timeout, and run

## Goal

On the dashboard, a project's checks are that project's. The checks section of the Features settings page shows the commands and the time limit of the project it is open on, beside its manifest's `checks:` and which applies, and adding, clearing, or changing one changes that project alone. A story's checks panel on the review page shows, runs, cancels, and tails that project's run of that story, so two projects with a story `S-0007` each show their own status and log.

## Acceptance criteria

- [x] The checks section of the settings page lists the open project's checks and time limit, its manifest's `checks:`, and which applies, and an add, clear, or time-limit change there writes that project's alone, with a test that proves it
- [x] `check` and `checks_timeout` are settings of a project, not of the host, in `flaiover/src/lib/settings.ts`, and the page says so
- [x] A story's checks panel shows the status and log of its own project's run, and run and cancel act on that run, with a test over two projects that each have a story of the same ID
- [x] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` say the checks settings and the checks panel are the project's

## Tasks
- T-3752 The settings page's checks section shows and changes the open project's checks and time limit
- T-3753 A story's checks panel shows, runs, and cancels its own project's run
- T-3755 Say in the dashboard's design and user docs that checks settings and a story's checks panel are the project's

## Notes

The host API methods are per project after S-0884 and S-0885; this story moves the dashboard onto them and proves the panel and the page show the project's own.

Each document this story writes, and the part that is its own:

- `design/system/flaiover-dashboard.md` § API (S-0011): the checks endpoints' lines, and the Features page's checks section where it is described.
- `docs/users/flaiover.md`: the paragraph on the checks settings and the review page's checks panel.

### Planning

Tasks, in two layers:

1. T-3752 (the settings page) and T-3753 (the checks panel) share no path and run together.
2. T-3755 writes the docs; it waits for T-3752 and T-3753, whose page and panel it describes.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/settings.ts` | layout: `SETTINGS_KINDS`, `HOSTWIDE` holds `check` and `checks_timeout`, `PER_PROJECT` |
| `flaiover/src/lib/components/SettingsPanel.svelte`, `flaiover/src/lib/components/SettingsPanel.svelte.test.ts` | layout: the `section-checks` form and its test |
| `flaiover/src/routes/api/settings/+server.ts`, `flaiover/src/routes/api/settings/settings.test.ts` | layout: the settings write route and its test |
| `flaiover/src/lib/server/writes.test.ts` | co-change: `flai touches suggest`, 6%; it drives the built flai's settings writes |
| `flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/components/Review.svelte.test.ts` | layout: the review page's checks tab, `loadChecks`, `watchChecks`, `runChecks` |
| `flaiover/src/routes/api/items/[id]/checks/checks.test.ts` | layout: the checks route's test, where the two-project case goes |
| `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | co-change: `flai touches suggest`, 16% and 14%; and design: the checks endpoints and the settings page |

Left out of `flai touches suggest`'s list: `flaiover/src/lib/review.ts` and its test (20%), which hold no checks code, and the flai paths it lists, which S-0884 and S-0885 change.

No folder touches. `after` S-0884: the checks panel reads the run kept under the project, through `checks.status` and `checks.tail` as S-0884 changes them. `after` S-0885: the settings page reads `settings.get`'s per-project checks and timeout and writes `settings.check` and `settings.checks_timeout` with the project, as S-0885 changes them.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 23m. Two Svelte components with their tests, two tests that drive the built flai over two projects, and svelte-check on the whole flaiover project. Delivery is set after S-0885's.
- Cost of delay value: waits for the operator's input on E-0037, asked on TH-1367.

### Accepted by the orchestrator

- Verified: d36e3bdce247e68cda907d477ed726454d8692ed
- At: 2026-12-08T07:08:21Z

Verdict: all 4 criteria met, no convention breach found; verified at d36e3bdce247e68cda907d477ed726454d8692ed.
- 1: flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/routes/api/settings/+server.ts, flaiover/src/routes/api/settings/settings.test.ts, flaiover/src/lib/server/writes.test.ts
- 2: flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts
- 3: flaiover/src/routes/api/items/[id]/checks/+server.ts, flaiover/src/routes/api/items/[id]/checks/checks.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts
- 4: design/system/flaiover-dashboard.md, docs/users/flaiover.md
