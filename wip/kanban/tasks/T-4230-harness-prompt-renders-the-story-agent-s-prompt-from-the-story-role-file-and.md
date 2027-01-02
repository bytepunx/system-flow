---
id: T-4230
type: task
nature: feature
title: harness.Prompt renders the story agent's prompt from the story role file and holds no prompt text
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:08:08Z
updated: 2027-01-02T09:09:10Z
transitions: []
stream: S-0998
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4227, T-4229]
---
# T-4230 harness.Prompt renders the story agent's prompt from the story role file and holds no prompt text

## Work

Make `Prompt` pick the situation, compute the fields from the `Request`, and render the project's `story.md`, else the baseline. Remove the story agent's text from `harness.go`: `rules`, `closeTasks`, `outside`, `instance`, `shared`, `answeredStep`, `delegation`, `review`, `startStory`, `takeUp`, the sentences of `SentBack`'s methods (`stays`, `then`, `byHand`, `replied`, `onReply`), and the `why` switch's sentences. Add a test that a project's own `story.md` reaches the prompt. Waits for T-4227, whose recorded prompts must still pass, and T-4229, whose baseline file it renders.

## Done when

- The golden test passes unchanged, and every test in `harness_test.go` passes.
- `harness.go` holds none of the story agent's prompt sentences.
- Tests cover a project with no `story.md`, which renders the baseline, and one whose template does not render, which stops the start with an error that names the file and `flai check`, as `startPrompt`'s does, and sends no prompt.

## Notes

- Planner (planner-S-0998, 2026-12-29): `Prompt` reads no file. It renders the role file the `Request` carries, as `startPrompt` does with `Builtin`, and the baseline when the `Request` carries none. Here a test sets the file on the `Request`; T-4651 fills it from the project, on the host and in a container.
- `providerEnv` in `flai/internal/serve/claudecheck.go` starts the adapter with neither a story nor a role, only to read its environment. `Prompt` renders the story's agent's prompt for it today, so the baseline must render with an empty story too.
- Planner (planner-E-0040, 2027-01-02), as confirmed on TH-1536 for S-0997's ADR: a template that names a field or situation this flai does not know does not stop the start. That prompt is the baseline's text, with a warning that names the file and the field. A template that does not parse, or fails for any other reason, still stops the start, as the Done when says. Test both.
- `SentBack` has more methods with text than the Work lists: `staysInContainer`, `fromRecord`, `wroteOn`, `reply`, `standing`, `actDone`, `listed`, `Replier`, and `repliedBy`. Those that give a whole sentence move to `story.md`. `Replier` stays if `flai serve` still calls it for its journal.
