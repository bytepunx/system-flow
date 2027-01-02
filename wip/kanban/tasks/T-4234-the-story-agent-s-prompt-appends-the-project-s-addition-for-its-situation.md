---
id: T-4234
type: task
nature: feature
title: The story agent's prompt appends the project's addition for its situation
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:12:02Z
updated: 2027-01-02T09:15:49Z
transitions: []
stream: S-0999
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/pilot/run_test.go]
after: [T-4232]
---
# T-4234 The story agent's prompt appends the project's addition for its situation

## Work

Append the rendered addition for the situation to the story agent's prompt, after a blank line, as `RenderStart` appends a strategic role's. Test each situation with and without an addition; without one the prompt equals the baseline's, and S-0998's golden test still passes. Waits for T-4232, whose cut and render it calls.

## Done when

- The tests pass, and the golden test of S-0998 is unchanged.
- A test covers an addition that does not render, which stops the start with an error that names `story.md`.

## Notes

- Planner (planner-S-0999, 2026-12-29): `flai/internal/pilot/run_test.go` added to the touches. In a container pilot renders the prompt, from a start request that carries the project's file (S-0998's T-4651). Test there too that a story's start whose file has an addition for its situation gives the inner harness a prompt that ends with it, since a field the request's JSON drops would lose the addition in a container alone.
- Planner (planner-S-0999, 2027-01-02), from what TH-1536 confirmed for S-0997's ADR, which has the last word:
  - **An addition that names a field or situation this flai does not know** does not stop the start. The prompt leaves that addition out, and the start warns with the file and the name, as S-0998's T-4230 does for the template. T-4232 drops it. Test that the rest of the project's prompt stays.
  - **The Done when's second line** is then the other case: an addition that does not parse, or that fails to render for any other reason.
  - **An addition goes to its own situation alone.** Test that a file with an addition for one situation leaves another situation's prompt equal to the baseline's.
