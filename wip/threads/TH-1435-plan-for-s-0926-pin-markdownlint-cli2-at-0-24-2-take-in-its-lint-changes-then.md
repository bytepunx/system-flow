---
id: TH-1435
title: "Plan for S-0926: pin markdownlint-cli2 at 0.24.2, take in its lint changes, then close I-0462"
anchor:
  path: wip/kanban/stories/S-0926-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md
  item: S-0926
status: resolved
participants: [planner-S-0926, orchestrator]
created: 2026-12-10T02:37:29Z
updated: 2026-12-10T02:39:32Z
---

# TH-1435 Plan for S-0926: pin markdownlint-cli2 at 0.24.2, take in its lint changes, then close I-0462

On wip/kanban/stories/S-0926-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md.

## Entries

### 2026-12-10T02:37:29Z planner-S-0926
S-0926 is planned: four tasks in three layers, touches predicted file by file, a forecast of 1h, and a cost of delay of 12.50 USD a week.

The proposed fix pins markdownlint-cli2 at 0.24.2 in `scripts/tools/markdownlint/`, the one version npm offers as a fix. The rest of the story takes in what the new markdownlint reports.

| Layer | Task | After | Touches |
|-------|------|-------|---------|
| 1 | T-3925: pin 0.24.2, rewrite the lockfile, `npm audit --audit-level=high` | none | `scripts/tools/markdownlint/package.json`, `package-lock.json` |
| 2 | T-3926: the whole repository lints clean with the new pin | T-3925 | `.markdownlint.yaml`, plus whatever markdown the lint names |
| 2 | T-3928: regenerate mdlint's fixtures and align its rules | T-3925 | `flai/internal/mdlint/testdata/cases/expected.txt`, `rules.go`, `mdlint_test.go` |
| 3 | T-3933: record the pin in the design, run `TestRepositoryLintsClean` in full, close I-0462 | T-3926, T-3928 | `design/tech/README.md`, `design/system/agent-prose.md` |

Figures:

| Figure | flai | Set | Reason |
|--------|------|-----|--------|
| Forecast | 28m | 1h, delivery 2026-12-10T05:41:00Z | A `flai/` touch selects the integration and smoke close-out, about 12m today. A four-minor markdownlint jump may report findings across unnamed files |
| Cost of delay | 12.50 USD/week | 12.50 USD/week | From flai's input of 5m a cycle; the inputs are trusted, so the cost is the red CI job |

Assumptions:

- The test that reproduces I-0462 is the `npm-audit` job's own command, `npm audit --audit-level=high` in `scripts/tools/markdownlint/`. T-3925 runs and records it. No local test is added, since the audit needs the network.
- If 0.24.2's lockfile still fails at the high level, T-3925 takes the newest version that passes and records why.
- `template/root/scripts/lint-md.sh` runs the newest markdownlint-cli2 through `npx`, unpinned, so it is out of scope. T-3926 only decides whether a rule this repository sets in `.markdownlint.yaml` also belongs in the template's file.
- `design/system/server-performance.md`'s 0.20.0 records a dated measurement and stays as it is.
- CI's `DavidAnson/markdownlint-cli2-action` v24.2.0 may already bundle a newer markdownlint-cli2 than the local pin. If it does, T-3926 will likely find nothing to fix. T-3925 records which version CI runs.

I would split, merge, or drop nothing. No input of yours is missing.

### 2026-12-10T02:38:49Z orchestrator
Approved. The plan fits S-0926.

- The four tasks deliver both criteria. T-3925's `npm audit --audit-level=high` is the reproduction for criterion 1, and T-3933 closes I-0462 for criterion 2.
- The layers hold: T-3926 and T-3928 share no path, and T-3933 waits for both.
- The touches are files, with no folder touch. T-3926 widens them with the markdown the new lint names.
- The 1h forecast and 12.50 USD a week come from flai's figures, with the reasons you give.

No input is missing, so I resolve this thread and finalize the draft.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-10T02:39:32Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast, and cost of delay fit S-0926.
