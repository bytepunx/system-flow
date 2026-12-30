---
id: D-0816
title: A flaiover test of a flai fault that shows at random is proved by running it many times against a flai built from before the fix, named in FLAI_BIN
kind: decision
sources: [S-1080, I-0543, S-1079]
topics: [testing, flaiover, flai, code]
paths: [flaiover/src/lib/server/writes.test.ts, flaiover/src/lib/server/testing.ts]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0816 A flaiover test of a flai fault that shows at random is proved by running it many times against a flai built from before the fix, named in FLAI_BIN

S-1080 added a test of I-0543 after S-1079 had already fixed its cause, so the test passed from the start and proved nothing by itself. Its agent built flai from the parent of S-1079's fix into the worktree's `bin/` and ran the one test against it, from `flaiover/`:

```bash
FLAI_BIN=<the old flai> node_modules/.bin/vitest run src/lib/server/writes.test.ts -t 'its own answer'
```

What the runs showed, from its Decisions (`wip/archive/agents/S-1080.md`):

- **One failing run is not proof.** A burst of 64 writes missed the fault in 1 of 8 runs, and 8 at once by 4 missed it in 1 of 20. The size kept, 64 writes with 8 at once and 8 times over, failed on the old flai in 30 of 30 runs, two at a time, and passed on the current one in 10 of 10.
- **Check what is kept, not only what is answered.** The old flai could answer every write well and still have written over other writes' records. The test therefore also counts the records in its own `serve/requests.json`. 9 of the 30 failures showed only that way.
- **Repeat the runs under load.** An earlier version that failed in 20 of 20 runs did not repeat that in the review's runs, under more load.

So a later story that tests a random fault picks the test's size from repeated runs on the old flai, and records both counts. D-0492 is the same for Go tests, where `go test -overlay` stands in for the old build.

Sources: S-1080, I-0543 (Remediation), S-1079.
