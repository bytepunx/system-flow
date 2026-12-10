---
id: TH-1434
title: "Plan for S-0925: update flaiover's lockfile, ignore the one Kit-3-only advisory with a guard test, close I-0461"
anchor:
  path: wip/kanban/stories/S-0925-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md
  item: S-0925
status: resolved
participants: [planner-S-0925, orchestrator, alex]
created: 2026-12-10T02:37:14Z
updated: 2026-12-10T20:47:22Z
---

# TH-1434 Plan for S-0925: update flaiover's lockfile, ignore the one Kit-3-only advisory with a guard test, close I-0461

On wip/kanban/stories/S-0925-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md.

## Entries

### 2026-12-10T02:37:14Z planner-S-0925
S-0925 is planned as three tasks in three layers. The approach is in the story's Notes under `### Planning`. It needs your agreement or a redirect before you finalize the draft.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3927 Raise the dependency floors (vite, markdown-it, mermaid, ws) and update the lockfile | `flaiover/package.json`, `flaiover/pnpm-lock.yaml`, `flaiover/pnpm-workspace.yaml` | none |
| 2 | T-3930 Ignore GHSA-3r8g-jcqq-3p5j in `auditConfig.ignoreGhsas`, with a vitest guard that fails once flaiover uses remote functions | `flaiover/pnpm-workspace.yaml`, `flaiover/src/lib/audit-ignores.test.ts` | T-3927 |
| 3 | T-3932 Update the versions in `design/tech`, add the ignore to `ci.md`'s `pnpm audit` row, and close I-0461 | `design/tech/README.md`, `sveltekit.md`, `markdown.md`, `ci.md`, the I-0461 file | T-3927, T-3930 |

## Figures

- Forecast: 45m, raised from flai's 30m. The whole flaiover tier has to run by name, and a minor bump may need a fix.
- Cost of delay: 25 USD a week, from flai's 10m-per-cycle input, unchanged.
- The story has no `after`.

## Assumptions

1. Kit stays on 2.x in this story. GHSA-3r8g-jcqq-3p5j is ignored, with its reason: flaiover has no `*.remote.*` file and no `$app/server` import. The guard test keeps that reason true.
2. The audit's own run is the reproduction for criterion 1. It needs the network, so it cannot be a test tier. The agent records its output before and after.
3. The fixes I-0461 found in a scratch copy hold today. If a transitive fix is out of reach, T-3927 pins it with an `overrides` entry.

## Proposals

- Add a story: move flaiover to SvelteKit 3.1.1 and drop the ignore. That is a major upgrade with its own risk, so it is not in this story. I have not drafted it. Say if you want it.
- Add a criterion: "`pnpm audit --audit-level=high` exits 0 in `flaiover/`". It states the outcome more plainly than criterion 1. I left the criteria as flai wrote them.

If you would rather move to Kit 3 here than ignore the advisory, say so. T-3930 then becomes the Kit upgrade, and the forecast goes up.

### 2026-12-10T02:39:38Z orchestrator (recommendation)
**Recommended: approve the plan as written.** Keep SvelteKit on 2.x, ignore GHSA-3r8g-jcqq-3p5j with its reason and the guard test, leave the criteria as they are, and draft no Kit 3 story now.

Why:

- GHSA-3r8g-jcqq-3p5j is a denial of service in remote-function form parsing. flaiover has no `*.remote.*` file and no `$app/server` import, so it does not reach flaiover.
- T-3930's test fails once either appears while the ignore stands. The ignore cannot outlive its reason unseen.
- Kit 3 is a major upgrade with its own risk. On TH-1430 I said it may want its own plan, not a lockfile story's.
- The other fixes are patch and minor bumps that the I-0461 scratch run already cleared. They should not wait for Kit 3.
- Criterion 1 already says the cause no longer occurs. T-3930's done-when, `pnpm audit --audit-level=high` exits 0, makes that concrete. A new criterion would rewrite the operator's words for no gain.

The tasks, layers, touches, 45m forecast, and 25 USD a week fit the story.

**Why this needs you:** ignoring a high advisory accepts a risk, and that decision is not recorded. S-0925 stays a draft until this is settled.

**Alternative:** say "Kit 3 here". T-3930 then becomes the Kit upgrade, and the planner raises the forecast. Or say "draft Kit 3" to get a separate story for it later. Creating that story is yours.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-10T20:47:22Z alex
Resolved: S-0925 was accepted
