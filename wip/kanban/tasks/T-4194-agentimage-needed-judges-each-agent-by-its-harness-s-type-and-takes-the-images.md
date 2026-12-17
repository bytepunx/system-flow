---
id: T-4194
type: task
nature: remediation
title: agentimage.Needed judges each agent by its harness's type and takes the images of the harness it names
status: backlog
parent: S-0995
owner: alex
created: 2026-12-17T08:34:03Z
updated: 2026-12-17T08:34:13Z
transitions: []
stream: S-0995
tags: [flai, images]
touches: [flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go]
---
# T-4194 agentimage.Needed judges each agent by its harness's type and takes the images of the harness it names

## Work

First layer: it waits for no task.

`agentimage.Needed` (`flai/internal/agentimage/agentimage.go`) counts an agent only when `a.Harness == harness.Container`, and takes every image from one map, the host's `container` entry. Give it a form that takes a resolver in place of that map: given an agent's harness name, it answers the harness's type and its images. An agent counts when its harness's type is container, whatever its name, and its harness image comes from the images of the harness it names. Two harnesses of type container with different images for one inner harness give both images, each once. The project's layer stays as it is: built over the image of the harness each agent names.

Add the resolver `check` and `cmd` can use outside `serve`, in `flai/internal/config/config.go`: a function over the host configuration, not forked by `ForProject`, that resolves a harness name for a project with `AgentStart.ResolveHarness` and answers its type and `Images`, the literal `container` falling back to the host-wide entry as today. `config` cannot import `harness`, so compare with `config.ContainerHarness`.

Add the resolver form beside today's `Needed` rather than changing its signature, so that this task changes no caller: its callers in `serve`, `check`, and `cmd` move to it in the next layer, which removes the old form.

## Done when

- A test in `flai/internal/agentimage/status_test.go` lists `Sandbox`'s harness image for an agent on a harness named `Sandbox` of type container, none for an agent on a named claude-code harness, and both images when two container harnesses name different images for claude-code.
- A test in `flai/internal/config/config_test.go` resolves `Sandbox` to type container and its images, and `container` to the host-wide entry.
- `flai test` on the files this task changed passes.

## Notes
