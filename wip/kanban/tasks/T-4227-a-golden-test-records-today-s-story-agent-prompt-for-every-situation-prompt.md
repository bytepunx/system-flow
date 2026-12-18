---
id: T-4227
type: task
nature: feature
title: A golden test records today's story agent prompt for every situation Prompt branches on
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:07:54Z
updated: 2026-12-17T21:07:54Z
transitions: []
stream: S-0998
tags: [cli]
touches: [flai/internal/harness/prompt_golden_test.go]
---
# T-4227 A golden test records today's story agent prompt for every situation Prompt branches on

## Work

Write `prompt_golden_test.go`: a table of `harness.Request` values, one per situation and variant the story's first criterion lists, each rendered by today's `Prompt` and compared with a file under `flai/internal/harness/testdata/story-prompts/`. An `-update` flag writes the files. Record them from today's code before any other task changes `harness.go`. Waits for no task.

## Done when

- The test passes on today's code and covers every branch of `Prompt` and its `why` switch for a story's agent.
- The recorded files are committed with the test.

## Notes
