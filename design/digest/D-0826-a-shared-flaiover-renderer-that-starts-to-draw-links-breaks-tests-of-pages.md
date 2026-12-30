---
id: D-0826
title: A shared flaiover renderer that starts to draw links breaks tests of pages outside the task's touches, since they list a page's links or find one by data-id, so the task searches flaiover's tests for both
kind: cause
sources: [S-1049, S-1052]
topics: [flaiover, sveltekit, testing, planning]
paths: [flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/DismissibleNotice.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts, flaiover/src/routes/board/+page.svelte]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [S-1052]
---

# D-0826 A shared flaiover renderer that starts to draw links breaks tests of pages outside the task's touches, since they list a page's links or find one by data-id, so the task searches flaiover's tests for both

S-1049 made `LogText.svelte` and `DismissibleNotice.svelte` draw each artifact ID in their text as an `IdLink`. Many pages draw these two, and two tests outside the task's touches then failed. From its narrative (`wip/archive/agents/S-1049.md`, Decisions):

> T-4460's sub-agent found two tests outside its touches that read link lists now changed by LogText's and the board notice's ID links: Inbox.svelte.test.ts expects the detail's S-0042 link, and cardmenu.svelte.test.ts finds a card's link inside its card. Fixed them myself and added them to the touches.

The two tests failed in two ways:

- `Inbox.svelte.test.ts` compared the whole list of links on the page, so one more link changed the list. It now expects the new link.
- `cardmenu.svelte.test.ts` found a card's link with `a[data-id="<ID>"]` anywhere on the page, and an ID link in the board's notice matched first. It now looks inside `[data-card="<ID>"]`.

So a planner or a story's agent whose task makes a shared component draw links searches the tests under `flaiover/src` for lists of links (`querySelectorAll('a')`) and for `a[data-id=`, on the pages that draw the component. It adds those test files to the task's touches before the task starts. A new test finds a link inside the element it belongs to. D-0794 says the same of tests that assert a command's old words.

S-1052 gave the board card links of its own and briefed its sub-agent with this entry. The same fault can sit in a page's own code, not only in its tests: the board page found a card by `a[data-id=` too. From its Decisions (`wip/archive/agents/S-1052.md`):

> the board page finds a card's own link with [data-card=ID] a[data-id=ID], since IdLinks on other cards and notices carry the same data-id (D-0826).

So the search for `a[data-id=` covers the pages under `flaiover/src/routes` as well as the tests.

Sources: S-1049, S-1052.
