---
id: T-4227
type: task
nature: feature
title: A golden test records today's story agent prompt for every situation Prompt branches on
status: in-progress
parent: S-0998
owner: alex
created: 2026-12-17T21:07:54Z
updated: 2027-01-02T12:59:54Z
transitions:
  - to: ready
    at: 2027-01-02T12:59:53Z
    by: agent-S-0998
  - to: in-progress
    at: 2027-01-02T12:59:54Z
    by: agent-S-0998
stream: S-0998
tags: [cli]
touches: [flai/internal/harness/prompt_golden_test.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 40
          cache_read: 152270
          cache_write: 31200
          cost: 0.0683
---
# T-4227 A golden test records today's story agent prompt for every situation Prompt branches on

## Work

Write `prompt_golden_test.go`: a table of `harness.Request` values, one per situation and variant the story's first criterion lists, each rendered by today's `Prompt` and compared with a file under `flai/internal/harness/testdata/story-prompts/`. An `-update` flag writes the files. Record them from today's code before any other task changes `harness.go`. Waits for no task.

## Done when

- The test passes on today's code and covers every branch of `Prompt` and its `why` switch for a story's agent.
- The test fails, naming the situation, when a recorded file is missing and when one differs from the prompt.
- The recorded files are committed with the test.

## Notes

- Planner (planner-S-0998, 2026-12-23): "sent back by flai" now has the variants `SentBack.Queue`, `Acceptance`, `Kluster`, and `State` (ADR-0312 §4), each with its own sentence in `SentBack.then` and its state in `SentBack.from`. Record each, resumed and in a new session, beside the pull request's send back and the one by hand. `probe`, the assistant's turn, and the roles `startPrompt` renders are no story agent's prompt, so they stay out of the table.
- Planner (planner-E-0040, 2026-12-29): the send back gained three more cases. Record `SentBack.RepliedIn` (S-1061) and `Replied` (ADR-0407 §3), each resumed and in a new session, and `Stays` (ADR-0401 §3), resumed and not. Record `review`'s three texts too (ADR-0405): with the verifier, with `verify` in `DisabledRoles`, and for a formula's instance. A resumed prompt leaves out the workflow's steps (D-0810), and the recorded files hold that.
- Planner (planner-E-0040, 2027-01-02): `Prompt` gained more cases since 2026-12-29. Record each, resumed and in a new session where it has both:
  - `SentBack.Job` (ADR-0432), from an acceptance and from a state's job.
  - `SentBack.Decided` (ADR-0433 §5), with `Answered`, with `RepliedIn`, and with `Replied`; and `Theirs` with and without it.
  - `SentBack.ActDone` (ADR-0436), with `RepliedIn` and with `Replied`.
  - `SentBack.Repeat` (ADR-0410 §4), and `staysInContainer` (ADR-0428 §4) beside the host's `stays`.
