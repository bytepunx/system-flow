---
title: Markdown rendering
updated: 2026-12-30
status: active
topics: [dashboard]
---

# Markdown rendering in flaiover

| Package | Version | Purpose |
|---------|---------|---------|
| `markdown-it` | 15.0 | Rendering, with `markdown-it-anchor` 10 for heading links and `markdown-it-task-lists` 2.1 for acceptance criteria checkboxes |
| `shiki` | 4.4 | Code block highlighting, lazy loaded after the HTML is in the DOM |
| `mermaid` | 12.4 | Diagrams from fenced `mermaid` blocks, rendered client side, lazy loaded. The lockfile holds its `es-toolkit` at 1.54, inside mermaid's own `^1.45.1` and past GHSA-mc5p-3gj7-h877, with no override (S-1077). `e2e/diagrams.e2e.ts` checks in Chromium that a document's flowchart, sequence, state, gantt, and ER diagrams are drawn; no tier runs it, so `scripts/flaiover-e2e.sh diagrams.e2e.ts` runs it by hand after a mermaid move |
| `@tailwindcss/typography` | 0.5 | Prose styling |

Rendering happens in the browser from the raw markdown `/api/docs/file` returns, so the SPA owns presentation. The server reads no project file: it asks flai on the host for the document with `doc.get`, and flai parses the front matter, so flaiover depends on no YAML parser (S-0074; `src/lib/server/no-project-files.test.ts` fails if `yaml` comes back). Relative `.md` links are rewritten to `/docs/<repo path>` explorer routes; anchors and absolute URLs are left alone. `src/lib/markdown.ts` (S-0012).

Two core rules of `src/lib/markdown.ts` add links of their own: `log_links` links a log path in text or in a code span to the log page (S-0785), and `id_links`, after it, links each artifact ID to where `idHref` says it leads (S-1051, [flaiover-dashboard.md](../system/flaiover-dashboard.md#links-to-artifact-ids)). Both leave text already inside a link, a heading's included, and fenced and indented code as they are, and `id_links` links a code span only when it holds one ID whole.

## Raw HTML is shown as text

markdown-it runs with `html: false`, so raw HTML in any markdown the dashboard renders, a `<script>`, an `<img onerror>`, or a `<div onclick>`, is shown as text and never becomes markup (S-0627, [I-0294](../issues/I-0294-the-dashboard-renders-repository-markdown-with-markdown-it-html-true-and-no.md)). Documents, item bodies, threads, and messages are written by agents, imported repositories, and forge reviews, and [safety.md](../conventions/safety.md) treats such content as data; with `html: true` any of them could run script in the operator's session, which can accept, move, and edit items. Every page and component that shows markdown takes its HTML from `render()`, so the one option covers them all.

- The task-list checkboxes and the heading permalinks are tokens the plugins make, which markdown-it prints whatever `html` says, so they still render.
- markdown-it's own link check refuses `javascript:`, `vbscript:`, `file:`, and non-image `data:` links, which then show as text; the link rewrite runs only on links that pass it.
- Mermaid runs with `securityLevel: 'strict'`.
- No document under `design/` or `docs/` relies on raw HTML outside code spans and fences. A sanitizer such as DOMPurify was weighed and not chosen: it adds a dependency and an allow-list to keep, for HTML no document needs.
