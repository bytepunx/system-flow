---
id: T-4230
type: task
nature: feature
title: harness.Prompt renders the story agent's prompt from the story role file and holds no prompt text
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:08:08Z
updated: 2026-12-17T21:08:08Z
transitions: []
stream: S-0998
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4227, T-4229]
---
# T-4230 harness.Prompt renders the story agent's prompt from the story role file and holds no prompt text

## Work

Make `Prompt` pick the situation, compute the fields from the `Request`, and render the project's `story.md`, else the baseline. Remove the story agent's text from `harness.go`: `rules`, `closeTasks`, `outside`, `instance`, `shared`, `answeredStep`, `delegation`, `startStory`, `takeUp`, and the `why` switch's sentences. Add a test that a project's own `story.md` reaches the prompt. Waits for T-4227, whose recorded prompts must still pass, and T-4229, whose baseline file it renders.

## Done when

- The golden test passes unchanged, and every test in `harness_test.go` passes.
- `harness.go` holds none of the story agent's prompt sentences.

## Notes
