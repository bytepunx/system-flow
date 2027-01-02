---
id: I-0570
title: "One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]"
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-29T02:57:18Z
last_reported: 2026-12-29T02:57:18Z
updated: 2027-01-02T08:59:41Z
---

# I-0570 One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]

## Description
One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]

## Instances

### 2026-12-29T02:57:18Z
Story: S-1077.
Found by T-4616's new end-to-end test, flaiover/e2e/diagrams.e2e.ts. With one of five diagrams broken on purpose, mermaid.run rejects; load() in flaiover/src/routes/docs/[...path]/+page.svelte catches it, clears the rendered html, and shows the error as "[object Object]". The other four diagrams and the document's text disappear with it, where mermaid's own per-diagram error svg would have kept the rest. Behaviour on main, not changed by S-1077.

## Remediation

Story S-1180 remediates this issue, created from it at 2027-01-02T08:59:41Z.
