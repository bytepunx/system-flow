---
id: T-4465
type: task
nature: improvement
title: A markdown core rule links each bare artifact ID outside links and code
status: done
parent: S-1051
owner: alex
created: 2026-12-23T05:55:42Z
updated: 2026-12-30T08:52:35Z
transitions:
  - to: ready
    at: 2026-12-30T08:44:38Z
    by: agent-S-1051
  - to: in-progress
    at: 2026-12-30T08:44:39Z
    by: agent-S-1051
  - to: done
    at: 2026-12-30T08:52:35Z
    by: agent-S-1051
stream: S-1051
tags: [dashboard]
touches: [flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts]
usage:
  source: log
  seconds: 476
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 5389
      cache_read: 1730192
      cache_write: 55326
      cost: 0.852
    - model: claude-sonnet-5-6
      input: 15
      output: 6352
      cache_read: 279793
      cache_write: 77082
      cost: 0.2842
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 20
          cache_read: 136450
          cache_write: 24054
          cost: 0.2026
---
# T-4465 A markdown core rule links each bare artifact ID outside links and code

## Work

Criteria 1, 2, and 4, the markdown half. It waits for nothing in this story; the story waits for S-1048's `lib/idlinks.ts`.

- A core rule beside `log_links`, after it, so log paths are already links. It splits text tokens with `splitIds` and wraps each ID in `link_open` and `link_close` tokens with its `idHref`. It skips tokens inside a link and fenced blocks. A code span whose whole content is one ID becomes a link around the code, as `log_links` does for a log path.
- An ID in a heading stays text: `markdown-it-anchor`'s `headerLink` permalink already wraps the heading's text in a link to its anchor, and its rule runs before `log_links`, so the rule's skip of text inside a link covers it. The heading's anchor stays what it was. Settled on TH-1598.

## Done when

- Unit tests cover an ID in prose, in a list, in a table, in a heading, where it stays text and the anchor is unchanged, inside a link, inside a fenced block, alone in a code span, inside a longer code span, and inside a log path.
- Tests also find that an ID inside a repository path, such as `wip/threads/TH-1595-plan.md`, stays text in prose and in a code span, and that text with no ID renders as it does now.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1051 added the second item of Done when, as approved on TH-1733.
