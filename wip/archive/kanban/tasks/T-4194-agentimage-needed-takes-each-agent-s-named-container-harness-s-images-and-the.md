---
id: T-4194
type: task
nature: remediation
title: agentimage.Needed takes each agent's named container harness's images, and the image job, flai check's agent.image, and flai image pass them
status: done
parent: S-0995
owner: alex
created: 2026-12-17T08:34:03Z
updated: 2026-12-17T15:35:32Z
transitions:
  - to: ready
    at: 2026-12-17T15:20:00Z
    by: agent-S-0995
  - to: in-progress
    at: 2026-12-17T15:20:02Z
    by: agent-S-0995
  - to: done
    at: 2026-12-17T15:35:32Z
    by: agent-S-0995
stream: S-0995
tags: [flai, images]
touches: [flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/check/image.go, flai/internal/check/image_test.go, flai/cmd/image.go, flai/cmd/image_test.go, docs/users/flai-reference.md]
after: [T-4192]
usage:
  source: log
  seconds: 930
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 67
      output: 19258
      cache_read: 5495542
      cache_write: 211449
      cost: 2.7724
---
# T-4194 agentimage.Needed takes each agent's named container harness's images, and the image job, flai check's agent.image, and flai image pass them

## Work

Second layer: it waits for T-4192, whose helper in `flai/internal/serve/agents_harness.go` resolves a story's agent in `serve`, and which also changes the `serve` package that `imagejob.go` builds in. It took in the cancelled T-4195: changing `Needed` in place and moving its callers in one task keeps every close green and leaves no second form behind.

`agentimage.Needed` (`flai/internal/agentimage/agentimage.go`) counts an agent only when `a.Harness == harness.Container`, and takes every image from one map, the host's `container` entry. Change it to take a resolver in place of that map: given an agent's harness name, it answers whether the harness is of type container and its images. An agent counts when its harness's type is container, whatever its name, and its harness image comes from the images of the harness it names. Two harnesses of type container with different images for one inner harness give both images, each once. The project's layer stays as it is: built over the image of the harness each agent names, or for the layer alone over the `container` entry's.

Add the resolver `check` and `cmd` use outside `serve`, in `flai/internal/config/config.go`: resolve a harness name for a project with `AgentStart.ResolveHarness` and answer whether its type is container and its `Images`, the literal `container` falling back to the host-wide entry as today. `config` cannot import `harness`, so compare with `config.ContainerHarness`.

Move every caller to it:

- `judgeProjectImages` in `flai/internal/serve/imagejob.go` resolves through the project's `AgentConfig` (`resolveHarness`), so `flai serve`'s image job makes the images of a story on `Sandbox`.
- `HostImages` and `AgentImage` in `flai/internal/check/image.go` stop looking up `Harnesses[config.ContainerHarness]` by key and resolve each agent's harness name with the config resolver, so `flai check`'s `agent.image` judges `Sandbox`'s images.
- `flai/cmd/image.go`'s `flai image status`, `ensure`, and `build` resolve the same way, so `flai image ensure` builds an image for an agent on `Sandbox`.

Change the help text of `flai image` and `flai image status` from "on the container harness" to "on a harness of type container" where it says so, and regenerate `docs/users/flai-reference.md` with `make flai-reference`.

## Done when

- A test in `flai/internal/agentimage/status_test.go` lists `Sandbox`'s harness image for an agent on a harness named `Sandbox` of type container, none for an agent on a named claude-code harness, and both images when two container harnesses name different images for claude-code.
- A test in `flai/internal/config/config_test.go` resolves `Sandbox` to type container and its images, and `container` to the host-wide entry.
- A test in `flai/internal/serve/imagejob_test.go` lists `Sandbox`'s image for a ready story on `Sandbox`.
- A test in `flai/internal/check/image_test.go` reports `agent.image` for a missing image of `Sandbox`, and nothing for an agent on a named claude-code harness.
- A test in `flai/cmd/image_test.go` has `flai image status` list `Sandbox`'s image.
- `grep -rn "Harness == harness.Container\|Harness != harness.Container" flai/internal flai/cmd` finds no comparison of an unresolved agent's harness name.
- `flai test` on the files this task changed passes, `TestReferenceIsCurrent` among them.

## Notes
