---
title: SvelteKit, Svelte, Vite, TypeScript, tests
updated: 2026-12-29
status: active
topics: [sveltekit]
---

# SvelteKit stack

| Package | Version | Purpose |
|---------|---------|---------|
| `@sveltejs/kit` | 2.70 | App framework, routing, server endpoints; the adapter is configured in `vite.config.ts`, and so is `version.pollInterval`, at which an open tab asks whether another build is deployed ([flaiover-dashboard.md](../system/flaiover-dashboard.md#a-new-build-under-an-open-tab-s-0942)) |
| `svelte` | 5.57 | UI, runes for state (runes forced on for project files) |
| `@sveltejs/adapter-node` | 5.5 | Node server output for the Docker image |
| `vite` | 8 | Build and dev server |
| `typescript` | 6 | Everywhere, `strict` on |
| `vitest` | 4.1 | Unit tests, including the metrics port fixture test; a `client` project runs `*.svelte.test.ts` component tests in jsdom |
| `jsdom` | 31.3 | DOM for Svelte component tests (S-0045). 31 brings parse5 8.1.1, past GHSA-wp8c-jm64-5g84, and has `window.matchMedia` with a 1024-pixel window, so a test of a narrow screen stubs it (S-1077) |
| `@playwright/test` | 1.63 | End-to-end against the template sample repo |
| `ws` | 8.23 | The agent endpoint `/agent` that flai on the host dials (ADR-0029, S-0072), and the live-events socket `/api/events` that each tab follows a project on (ADR-0182, S-0454; `$lib/server/events-socket.ts`). SvelteKit has no WebSocket support, so `flaiover/server.js` wraps adapter-node's handler and hands each upgrade to the router by path in `$lib/server/agent.ts`, which gives `/api/events` to the events socket and the rest to the hub; a Vite plugin in `vite.config.ts` does the same for the development server. `@types/ws` for development |
| `eslint`, `prettier` | 10, 3.9 | Lint and format as scaffolded by `sv create` |

Exact versions are in `flaiover/pnpm-lock.yaml`. Scaffolded with `sv create` on 2026-09-17 (S-0011).

Decision: [ADR 0007](../adrs/0007-sveltekit-spa-with-node-adapter-in-docker.md).

## Why

- The brief asks for SvelteKit and Tailwind. Svelte 5 runes give simple client state for the board and filters.
- `adapter-node` because the app must read a mounted filesystem; a static adapter cannot. The UI still runs as an SPA with `ssr = false`.
- Vitest and Playwright are the SvelteKit defaults and need no extra integration.
