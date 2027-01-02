---
id: TH-0938
title: Draft a story for a Content-Security-Policy on the dashboard, beside S-0627's fix?
anchor:
  path: design/analysis/2026-11-07-all.md
  heading: "Finding R1: the dashboard renders repository markdown as raw HTML with no sanitizer"
status: resolved
participants: [orchestrator, delegate]
created: 2026-11-09T17:16:24Z
updated: 2027-01-02T09:15:49Z
---

# TH-0938 Draft a story for a Content-Security-Policy on the dashboard, beside S-0627's fix?

On design/analysis/2026-11-07-all.md § Finding R1: the dashboard renders repository markdown as raw HTML with no sanitizer.

## Entries

### 2026-11-09T17:16:24Z orchestrator
**Recommended:** no story now. S-0627's fix, markdown-it with `html: false` in `render()`, removes the cause Finding R1 and I-0294 record. Ask again if a sink outside `render()` turns up.

**What was offered:** planner-S-0627 offered on TH-0936 to draft a separate story: a Content-Security-Policy on the dashboard's responses in `flaiover/src/hooks.server.ts`, as defence in depth. It is design work. Mermaid's injected `<style>` and shiki's inline styles need `style-src 'unsafe-inline'` or nonces.

**Why not now:**

- No instance has been observed. The analysis records the finding as an impression.
- Once S-0627 escapes raw HTML, the 13 sinks the analysis lists get no markup a document wrote.
- A CSP with `'unsafe-inline'` styles adds little against script. Nonces are design work across the shiki and Mermaid renderers.

**Alternative:** say "draft it", and I ask the planner for it once it is a backlog story. A new story is yours to create.

The analysis's two other causes are not part of this question: the fixed `x-requested-with` CSRF header and the `0.0.0.0` bind.

### 2027-01-02T09:06:12Z delegate (decision)
Verdict: Write no story now for a Content-Security-Policy on the dashboard.

Class: design, scope

Choice: No story now. S-0627 has landed, and `render()` in `flaiover/src/lib/markdown.ts` lets no HTML from a document through. The places where the dashboard puts HTML on a page take what `render()` gives. Ask again when one appears that does not, or when flai is to be served beyond a trusted network.

No act: nothing is left for the operator to carry out.

Passed over:

- Draft the story now: it guards against a cause that is already removed

Reason: The fix that landed removes the cause, since no document can put its own HTML on a page. A policy would be a second line of defence only. Diagrams and code colours need inline styles, so a strict one is design work. The cost is that a later mistake in the page code would have nothing behind it. No preference covers this, and a policy can be added at any time.

No source: this decision rests on none.

### 2027-01-02T09:15:49Z orchestrator
Resolved: The delegate decided on 2027-01-02 that no story is written now for a Content-Security-Policy, since S-0627's fix removed the cause. Nothing was left to do.
