---
id: D-0750
title: A criterion on how an open dashboard tab meets a new build is checked by a Playwright test in flaiover/e2e, run by hand with scripts/flaiover-e2e.sh, whose second build is /_app/version.json answered with another name
kind: decision
sources: [S-0942, T-3982, S-0955, S-1052]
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

S-0955 walked its Assistant page end to end the same way, in `flaiover/e2e/assistant.e2e.ts` against a fake host and a fake events socket, and ran it by hand on this entry. From S-0955's narrative (`wip/archive/agents/S-0955.md`, Decisions):

```text
The e2e walk is run by hand with scripts/flaiover-e2e.sh, as no tier runs flaiover/e2e (D-0750).
```

So a Playwright walk of any flaiover page, not only a new build's, lives in `flaiover/e2e` and is run by hand.

S-1052 added a case to `flaiover/e2e/board-layout.e2e.ts` for a board card whose link is stretched over it with an overlay. Its planner gave the reason in the story's Notes: "A browser shows what jsdom cannot: a click through the overlay and the keyboard order." jsdom lays nothing out, so no component test sees whether an overlay covers a tooltip or a link. Its narrative (`wip/archive/agents/S-1052.md`, Next steps) says again that no tier runs the file.

Sources: S-0942, T-3982, S-0955, S-1052.
