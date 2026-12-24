---
id: D-0792
title: "A flaiover test that mocks $app/paths defaults resolve's params to {}, since a component that draws Actions reaches sitemenu, which calls resolve() with a route alone"
kind: cause
sources: [S-1032]
topics: [flaiover, sveltekit, code]
paths: [flaiover/src/lib/sitemenu.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/EditorDialog.svelte.test.ts, flaiover/src/lib/components/Actions.svelte]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0792 A flaiover test that mocks $app/paths defaults resolve's params to {}, since a component that draws Actions reaches sitemenu, which calls resolve() with a route alone

S-1032 found that the `$app/paths` mock in `DocEditor.svelte.test.ts` and `EditorDialog.svelte.test.ts` broke once those components drew actions. Its narrative's decision says:

> The $app/paths mock in DocEditor.svelte.test.ts and EditorDialog.svelte.test.ts now defaults its param to {}. Actions calls resolve() with no params through sitemenu.

`flaiover/src/lib/sitemenu.ts` calls `resolve('/workflow/orchestrator')` and others with a route and no params. A mock written as `resolve: (route, params) => route.replace('[id]', params.id)` throws on such a call. Write the mock's second argument as `params: Record<string, string> = {}` in any test whose component reaches `Actions.svelte` or `sitemenu`.

Source: S-1032's narrative, `## Decisions`.
