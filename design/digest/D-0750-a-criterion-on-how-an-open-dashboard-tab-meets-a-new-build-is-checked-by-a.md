---
id: D-0750
title: A criterion on how an open dashboard tab meets a new build is checked by a Playwright test in flaiover/e2e, run by hand with scripts/flaiover-e2e.sh, whose second build is /_app/version.json answered with another name
kind: decision
sources: [S-0942, T-3982]
topics: [flaiover, dashboard, testing]
paths: [flaiover/e2e, scripts/flaiover-e2e.sh]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: [S-0955]
---

# D-0750 A criterion on how an open dashboard tab meets a new build is checked by a Playwright test in flaiover/e2e, run by hand with scripts/flaiover-e2e.sh, whose second build is /_app/version.json answered with another name

S-0942 made an open dashboard tab reload itself once a new build is deployed. Its criterion is about a real browser across a replaced container. Its narrative's Decisions (`wip/archive/agents/S-0942.md`) say how it was checked:

```text
T-3982: the criterion is checked by an end-to-end test, flaiover/e2e/new-build.e2e.ts, run with scripts/flaiover-e2e.sh, which downloaded Playwright's Chromium 1243 to ~/.cache/ms-playwright. A one-off command that built the dashboard twice and copied both builds was refused by the session's permissions and was not retried.
```

The test needs no second build. It serves one real build and answers `/_app/version.json` with another name through Playwright's `page.route`, so SvelteKit's own check finds a new build. It then marks `window` to tell whether the page has reloaded.

No tier in `system-flow.yaml`'s `tests` runs `flaiover/e2e`, so `flai test` and a close-out pass without it. A story that changes what these tests cover runs the script by hand.

Sources: S-0942, T-3982.
