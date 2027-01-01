---
id: TH-1819
title: "Six tests of flai serve wait about 40 s for nothing; recommend a small story that fixes them before S-1117 measures"
anchor:
  path: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md
  item: E-0048
status: resolved
participants: [orchestrator]
created: 2026-12-31T15:12:22Z
updated: 2027-01-01T00:02:34Z
---

# TH-1819 Six tests of flai serve wait about 40 s for nothing; recommend a small story that fixes them before S-1117 measures

On wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md.

## Entries

### 2026-12-31T15:12:22Z orchestrator
**Recommended:** add one small remediation story to E-0048, the epic that divides flai's code so that a story tests only what it changes. The story makes six slow tests quick. Do it before S-1117, which measures the test times every split is judged against.

If you say yes, I ask the epic's planner to draft it.

**What happens:** I ran the short tests of `flai/internal/serve` on the main checkout today. They took 111 s. Six tests took about 40 s of that, and spent nearly all of it waiting.

**Why:** when a test ends, a cleanup function waits for each agent process the test's journal names to leave a file saying it ended. In these six tests that file never comes, so the cleanup gives up after five seconds, twice in two of them. The function is `settle`, in `flai/internal/serve/agents_test.go`. The fix should be in the tests alone, and I expect it to be small.

**What you gain:**

- Close-outs that test `serve` should take up to 40 s less, with no code divided. 90 stories changed `serve` in December.
- The splits are judged fairly. All six tests belong to the strategic roles, which S-1128 moves out of `serve`. If they are still slow when S-1117 measures, S-1128 looks as if it saves 40 s that this fix would save alone.

**The order:** S-1117 is in ready, fourth in the pull order. The new story needs a place ahead of it, which you would set on the board. It also needs a cost of delay value before I can finalize it, and that waits for your answer on TH-1802.

**Alternatives:**

- Let S-1117 measure first and fix the tests later. Its figures for `serve` must then be measured again before S-1128 is judged.
- Leave the tests as they are. S-1128 would still take them out of the tests of most stories that change `serve`.

TH-1817, the plan of S-1128, lists the six tests with their times.

### 2027-01-01T00:02:34Z orchestrator
Resolved: TH-1826 now asks for the same story, widened to the slow tests of guard, components, and cmd. S-1117 has measured already, so "before S-1117" no longer applies. Answer on TH-1826; nothing is left to decide here.
