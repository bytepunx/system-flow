---
id: T-4651
type: task
nature: feature
title: flai serve hands the project's story.md to its story's agent's start, on the host and in a container
status: backlog
parent: S-0998
owner: alex
created: 2026-12-29T22:22:37Z
updated: 2027-01-02T09:09:12Z
transitions: []
stream: S-0998
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/role_test.go, flai/internal/serve/container_test.go, flai/internal/harness/harness.go, flai/internal/harness/container.go, flai/internal/harness/container_test.go, flai/internal/pilot/run_test.go, design/system/flai-cli.md]
after: [T-4230]
---
# T-4651 flai serve hands the project's story.md to its story's agent's start, on the host and in a container

## Work

T-4230 renders the story role file the `harness.Request` carries. This task puts the project's file there, at every start and resume of a story's agent.

- **On the host.** `builtinFile` in `flai/internal/serve/agents_start.go` gives a role file to the strategic roles alone and returns at once for a story. Load the project's `story.md` for a story's start with the reader T-4228 writes. With no file, leave the request as it is, so that `Prompt` renders the baseline.
- **In a container.** pilot renders the prompt itself, inside the container, from the start request: `prepare` in `flai/internal/pilot/run.go` calls the inner adapter's `Start`, which calls `Prompt`. A story's container mounts its worktree and, of the main checkout, no `design/` folder. So the start request must carry the file, as an optional field that `pilotRequest` in `flai/internal/harness/container.go` keeps. Document the field in the table under "The start request" in `design/system/flai-cli.md`.
- **Which copy.** Read the main checkout's, not the worktree's, which the story's agent may edit. S-0997's ADR decides this. If it chooses the worktree's copy, pilot reads it from the mount instead, in `builtin` in `run.go`, and the request needs no field.

Waits for T-4230, whose request field and render it fills, and which changes `harness.go` too.

## Done when

- A test starts a story's agent on the host in a project with its own `story.md`, and the prompt holds that file's text.
- A test starts one on the container harness, and the prompt pilot gives the inner harness holds that file's text and is the container's, closing tasks with `task_done`.
- Tests cover a project with no `story.md`: both starts render the baseline, and the start request has no new field.
- Tests cover a `story.md` that does not parse or cannot be read: the start follows S-0997's ADR, and a refusal names the file and `flai check` and starts no process.
- A test shows that a copy changed in the story's worktree alone does not reach the prompt, unless the ADR chooses the worktree's copy.
- `design/system/flai-cli.md` lists the start request's new field.

## Notes

- Planner (planner-S-0998, 2026-12-29): `Read` in `flai/internal/pilot/request.go` refuses a field `harness.Request` does not have. An image built from an older flai would refuse the new field, so leave it out of the request when the project has no file.
- Planner (planner-E-0040, 2027-01-02): TH-1534 confirmed that the ADR recommends the main branch's copy, read with git, for every reader. So read `story.md` with `git show <main>:<path>` on the host, in place of the main checkout's copy the Work assumes, unless the ADR decides otherwise. Test that an edit in the main checkout that is not committed does not reach the prompt.
