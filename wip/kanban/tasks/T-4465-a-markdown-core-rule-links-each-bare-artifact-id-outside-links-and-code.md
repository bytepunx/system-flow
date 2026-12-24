---
id: T-4465
type: task
nature: improvement
title: A markdown core rule links each bare artifact ID outside links and code
status: backlog
parent: S-1051
owner: alex
created: 2026-12-23T05:55:42Z
updated: 2026-12-23T05:55:42Z
transitions: []
stream: S-1051
tags: [dashboard]
touches: [flaiover/src/lib/markdown.ts, flaiover/src/lib/markdown.test.ts]
---
# T-4465 A markdown core rule links each bare artifact ID outside links and code

## Work

Criteria 1, 2, and 4, the markdown half. It waits for nothing in this story; the story waits for S-1048's `lib/idlinks.ts`.

- A core rule beside `log_links`, after it, so log paths are already links. It splits text tokens with `splitIds` and wraps each ID in `link_open` and `link_close` tokens with its `idHref`. It skips tokens inside a link and fenced blocks. A code span whose whole content is one ID becomes a link around the code, as `log_links` does for a log path.
- The heading anchor from `markdown-it-anchor` is computed from the heading's text, so the anchor stays what it was.

## Done when

- Unit tests cover an ID in prose, in a list, in a table, in a heading with its anchor unchanged, inside a link, inside a fenced block, alone in a code span, inside a longer code span, and inside a log path.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
