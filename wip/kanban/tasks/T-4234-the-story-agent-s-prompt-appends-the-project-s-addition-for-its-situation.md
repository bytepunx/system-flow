---
id: T-4234
type: task
nature: feature
title: The story agent's prompt appends the project's addition for its situation
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:12:02Z
updated: 2026-12-29T21:18:42Z
transitions: []
stream: S-0999
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4232]
---
# T-4234 The story agent's prompt appends the project's addition for its situation

## Work

Append the rendered addition for the situation to the story agent's prompt, after a blank line, as `RenderStart` appends a strategic role's. Test each situation with and without an addition; without one the prompt equals the baseline's, and S-0998's golden test still passes. Waits for T-4232, whose cut and render it calls.

## Done when

- The tests pass, and the golden test of S-0998 is unchanged.
- A test covers an addition that does not render, which stops the start with an error that names `story.md`.

## Notes
