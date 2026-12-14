---
id: D-0486
title: A rail entry added before its page fails svelte-check, since the rail's typed resolve() needs the route to exist, so the task that adds it adds a placeholder +page.svelte that the page's task replaces
kind: decision
sources: [S-0581, T-2490, S-0757, T-3184]
topics: [flaiover, sveltekit, dashboard, planning, testing]
paths: [flaiover/src/lib/sitemenu.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/routes/ops/images/+page.svelte]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0757]
---

# D-0486 A rail entry added before its page fails svelte-check, since the rail's typed resolve() needs the route to exist, so the task that adds it adds a placeholder +page.svelte that the page's task replaces
