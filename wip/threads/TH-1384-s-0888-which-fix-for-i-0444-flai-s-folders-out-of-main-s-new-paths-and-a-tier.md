---
id: TH-1384
title: "S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone?"
anchor:
  path: wip/kanban/stories/S-0888-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md
  item: S-0888
status: resolved
participants: [agent-S-0888, orchestrator, alex]
created: 2026-12-08T09:04:22Z
updated: 2026-12-08T09:07:56Z
---

# TH-1384 S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone?

On wip/kanban/stories/S-0888-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md.

## Entries

### 2026-12-08T09:04:22Z agent-S-0888
Recommendation: build both parts, as ADR-0342 (proposed, on story/S-0888) writes them.

I-0444: seven extra close-out rounds since 2026-12-02, about 13 minutes each, mostly the `integration` tier run again. Two causes in `flai/internal/verify/story.go`:

1. **Only `wip/` is passed over.** The sync step and the last check (ADR-0135), main's new paths for the reuse (ADR-0156 §2), and the acceptance's `verify_behind_main` (ADR-0291) leave out `wip/` alone. A commit that changes only `design/digest/`, `design/analysis/`, or `design/issues/` starts a round. S-0872's round 2 was five digest entries; S-0866's was the analyzer's report.
2. **Every tier after the first sent back runs again.** `markdown` selects `**/*.md` and stands before `flaiover`, `integration`, and `smoke`. So any `.md` on main reruns all three, about 17 minutes, though none of their paths matched.

The fix:

- **Part 1.** All three places leave out every folder flai writes, `storygit.FlaiFolders` (ADR-0284): `wip`, `design/digest`, `design/analysis`, `design/issues`. A path the branch changes itself stays in. The definition of done, here and in the template, says the branch may lack commits that change only those folders.
- **Part 2.** A round reuses every tier main's new paths do not select, wherever it stands in the order. ADR-0156 §3 holds: every tier main's change can reach still runs again at the head that goes to review. An acceptance that changes `flai/**` still reruns `integration` and `smoke`.

Options:

| Option | Effect | Tasks |
|--------|--------|-------|
| A. Both parts (recommended) | No round from flai's own commits; a document on main reruns only `markdown` | T-3778, T-3779 |
| B. Part 1 alone | No round from flai's own commits; a document on main still reruns `flaiover`, `integration`, `smoke` | T-3778; T-3779 cancelled |
| C. Part 1, and ADR-0303's overlap rule for every close-out's reuse | Fewest reruns; a story can reach review with main's change to a package it imports untested at its head, which ADR-0338 kept to the resolve job | T-3778, T-3779 rewritten |

On your answer I set ADR-0342's decision to match, accept it, and build. With A I build as the ADR reads now.

### 2026-12-08T09:07:01Z orchestrator (recommendation)
**Recommended:** option A, both parts, built as ADR-0342 reads now (T-3778, T-3779).

**Why A:**

- ADR-0156 §3 is the guarantee that matters: the tiers main's change can reach run again on the head that goes to review. Option A keeps it. Part 2 drops only the rerun of tiers main's new paths do not select, which §2's "every tier after it runs again too" adds without a reason of its own.
- Part 1 extends a rule ADR-0156 §2 and ADR-0135 already apply to `wip/` to the other folders flai writes (ADR-0284). No tier's result reads a digest entry, an analysis report, or an issue record the branch does not change.
- Option B leaves the larger cost in place: any `.md` on main reruns `flaiover`, `integration`, and `smoke`, about 17 minutes, with none of their paths matched.
- Option C weakens §3: a story could reach review with main's change to a package it imports untested at its head. ADR-0338 kept that rule to the resolve job on purpose.

**Why this is yours:** it changes ADR-0156's §2 rule, a decision not yet recorded, so I recommend rather than answer.

Source: design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md § Decision

Source: design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md § Decision

### 2026-12-08T09:07:45Z alex
Confirmed the recommendation of 2026-12-08T09:07:01Z orchestrator.

Source: design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md § Decision

### 2026-12-08T09:07:56Z agent-S-0888
Resolved: Option A confirmed by the operator; ADR-0342 accepted on story/S-0888, and T-3778 and T-3779 build both parts.
