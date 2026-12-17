---
id: D-0767
title: A Playwright test in flaiover/e2e that fakes /api/board takes its answer from flaiover/src/lib/board.fixture.ts, a Board built from baselineFlow, since svelte-check reads flaiover/src and not flaiover/e2e, so an e2e file's own literal falls behind the board's answer unseen
kind: cause
sources: [I-0480, S-0992]
topics: [flaiover, dashboard, testing, sveltekit]
paths: [flaiover/src/lib/board.fixture.ts, flaiover/src/lib/lanes.fixture.ts, flaiover/e2e/board-layout.e2e.ts, flaiover/e2e/project-switcher.e2e.ts, flaiover/e2e]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0767 A Playwright test in flaiover/e2e that fakes /api/board takes its answer from flaiover/src/lib/board.fixture.ts, a Board built from baselineFlow, since svelte-check reads flaiover/src and not flaiover/e2e, so an e2e file's own literal falls behind the board's answer unseen

I-0480 recorded that `flaiover/e2e/board-layout.e2e.ts` failed: its faked `/api/board` answer was a literal with no lanes or transitions, which the board has read since S-0753. svelte-check reads `flaiover/src` and not `flaiover/e2e`, so nothing flagged the stale literal.

S-0992 fixed it. From I-0480's fix:

> The Playwright tests' fakes of /api/board now come from flaiover/src/lib/board.fixture.ts, built from baselineFlow and declared a Board, so svelte-check, which reads flaiover/src, fails when the board's answer gains a field they lack (shown by dropping the lanes from the fixture).

The fixture gives `fakeBoard(cards, more)` and `boardCard(id, status, more)`. Its `wip_limits` come from `baselineFlow`'s lanes, not a literal, so the fake board and its lanes cannot disagree (`wip/archive/agents/S-0992.md`, Decisions). Its imports are relative, since Playwright does not resolve SvelteKit's `$lib` alias.

So a new Playwright test that fakes the board imports `fakeBoard` from `flaiover/src/lib/board.fixture.ts` rather than writing its own answer. A change to the board's shape updates `lanes.fixture.ts` (D-0681), and `board.fixture.ts` follows from it. No tier runs `flaiover/e2e`, so run `scripts/flaiover-e2e.sh` by hand (D-0750).

Sources: I-0480, S-0992 (`wip/archive/agents/S-0992.md`).
