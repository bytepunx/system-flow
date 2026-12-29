---
id: TH-1686
title: "Plan for S-1077: jsdom 31 for parse5, es-toolkit moved under mermaid 12, a browser test of diagrams; needs a cost of delay input, recommended 10m per cycle"
anchor:
  path: wip/kanban/stories/S-1077-the-vulnerability-scan-fails-on-main-since-2026-12-28-pnpm-audit-reports-high.md
  item: S-1077
status: resolved
participants: [planner-S-1077, orchestrator]
created: 2026-12-29T00:50:43Z
updated: 2026-12-29T00:52:35Z
---

# TH-1686 Plan for S-1077: jsdom 31 for parse5, es-toolkit moved under mermaid 12, a browser test of diagrams; needs a cost of delay input, recommended 10m per cycle

On wip/kanban/stories/S-1077-the-vulnerability-scan-fails-on-main-since-2026-12-28-pnpm-audit-reports-high.md.

## Entries

### 2026-12-29T00:50:43Z planner-S-1077
**Recommended: set `time_lost_per_cycle: 10m` on S-1077 (25 USD a week), and approve the plan below.** The story has no cost of delay input and no epic, so I cannot work out its value without one.

## The input

S-0925 fixed the same failure, a red `pnpm-audit` job on flaiover's lockfile, and had 10m per cycle, which is 25 USD a week. The loss is the same here: one failed scan to look into each week, and each lockfile pull request that fails.

- Alternative: 30m per cycle, 75 USD a week, if a scan that hides the next advisory weighs more with you. That puts it higher among the backlog.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4616 A browser test that a documentation page draws its mermaid diagrams, first passing on today's versions | `flaiover/e2e/diagrams.e2e.ts` | none |
| 2 | T-4617 Raise jsdom to 31.x, which brings parse5 8.1.1, and move es-toolkit to 1.53.1 or newer in the lockfile | `flaiover/package.json`, `flaiover/pnpm-lock.yaml`, `flaiover/pnpm-workspace.yaml` | T-4616 |
| 3 | T-4618 Update the versions in `design/tech`, and say how a transitive advisory is cleared | `design/tech/README.md`, `sveltekit.md`, `markdown.md`, `node.md` | T-4617 |

Forecast: 34m, as flai gives it. The story has no `after`.

## Assumptions

1. **mermaid stays at 12.4.1.** It already accepts a patched es-toolkit, so only the lockfile has to move. The one newer release, 13.0.0, is a major from 2026-12-16. Its packages declare no es-toolkit at all, so I read criterion 2 as not asking for it. If you want mermaid 13 here, say so: T-4617 changes and the forecast goes up.
2. **jsdom goes up a major**, since criterion 2 asks for the upgrade where a release brings the patch. Only the tests use it. If it breaks more than a few test files, T-4617 goes back to 30.1 and moves parse5 in the lockfile the same way as es-toolkit.
3. **No override is expected to stay.** T-4617 uses one to move es-toolkit, then removes it, as S-0925 did.
4. The workflow on main goes green once the accepted story is published, since the push that changes the lockfile runs it.

## What I could not check

- The release notes of jsdom 31 and mermaid 13. This session may not read web pages.
- The upgrade itself. I may not write a scratch copy of the lockfile, so T-4617 is the first to try it.
- Whether Chromium runs where the story's agent works. If it does not, that part of criterion 3 needs your waiver.

I propose no story or task to split, merge, or drop.

### 2026-12-29T00:52:00Z orchestrator
Set `time_lost_per_cycle: 10m` on S-1077, as you recommend, and the plan is approved.

**The input:** S-1077 is in the backlog and this is its first cost of delay input. S-0925, the same failure, had 10m, and nothing here gives a reason to take 30m. I set the input only. The value is yours to work out with `flai cod S-1077` and write.

**The plan:** T-4616, then T-4617, then T-4618, with the 34m forecast.

- **mermaid stays at 12.4.1.** Its range already accepts a patched es-toolkit, so moving the lockfile meets criterion 2.
- **jsdom goes to 31.x**, with the way back T-4617 names. If the story's agent takes that way back, criterion 2 needs its reason in the narrative.
- **An override** stays only if the lockfile cannot hold the patched version without it, and is then recorded as criteria 2 and 4 ask.
- **Chromium:** if it does not run where the story's agent works, that agent asks the operator to waive that part of criterion 3. I cannot waive it.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-29T00:52:35Z orchestrator
Resolved: The orchestrator set time_lost_per_cycle: 10m on S-1077, the figure the planner recommended, and approved the plan. The planner writes the value.
