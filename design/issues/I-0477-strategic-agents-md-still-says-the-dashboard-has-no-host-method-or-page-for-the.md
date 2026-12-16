---
id: I-0477
title: strategic-agents.md still says the dashboard has no host method or page for the assistant, below the paragraphs that describe both
class: defect
status: closed
count: 1
first_reported: 2026-12-14T06:11:04Z
last_reported: 2026-12-14T06:11:04Z
updated: 2026-12-16T02:48:25Z
usage:
  strategic:
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12546
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
---

# I-0477 strategic-agents.md still says the dashboard has no host method or page for the assistant, below the paragraphs that describe both

## Description
strategic-agents.md still says the dashboard has no host method or page for the assistant, below the paragraphs that describe both

## Instances

### 2026-12-14T06:11:04Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). S-0953 wrote the sentence when the assistant had only its command; S-0954 and S-0955 added the host methods and the page and left it standing. An agent primed with the section reads two answers. No measured cost.

## Impact
design/system/strategic-agents.md line 1255, under "What the assistant does not do": "The dashboard has no host method or page for it: a shell's `flai assistant` is the way in." Line 1240 of the same file, under "From the dashboard": "The dashboard reaches the assistant through flai serve's host API, not through `flai assistant`" (ADR-0374, S-0954). The explorer read flai/internal/hostapi/assistant.go lines 402 to 422, the five host methods, and design/system/flaiover-dashboard.md line 402, the Assistant page (S-0955).

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).
Closed 2026-12-16T02:48:25Z: S-0970: the sentence is gone from strategic-agents.md's "What the assistant does not do", whose section now says what the assistant does and how the dashboard reaches it
