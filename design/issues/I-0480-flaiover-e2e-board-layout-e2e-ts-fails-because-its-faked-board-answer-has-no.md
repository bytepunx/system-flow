---
id: I-0480
title: flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-16T05:39:35Z
last_reported: 2026-12-16T05:39:35Z
updated: 2026-12-17T11:39:11Z
---

# I-0480 flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753

## Description
flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753

## Instances

### 2026-12-16T05:39:35Z
Story: S-0971.
Found in S-0971, running the board's end-to-end tests by hand: both tests, at 390px and 1440px, fail. A temporary copy of the file whose faked /api/board answer also spreads baselineFlow from flaiover/src/lib/lanes.fixture passed both, so the fixture is what is stale and not the board.

## Remediation

Story S-0992 remediates this issue, created from it at 2026-12-17T08:26:35Z.
Closed 2026-12-17T11:39:11Z: S-0992. The Playwright tests' fakes of /api/board now come from flaiover/src/lib/board.fixture.ts, built from baselineFlow and declared a Board, so svelte-check, which reads flaiover/src, fails when the board's answer gains a field they lack (shown by dropping the lanes from the fixture). board-layout.e2e.ts and project-switcher.e2e.ts take their answer from it, and all six of their tests pass in Playwright, where both board-layout tests failed before.
