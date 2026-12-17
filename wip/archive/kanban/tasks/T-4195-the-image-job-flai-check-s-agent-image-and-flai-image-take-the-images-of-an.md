---
id: T-4195
type: task
nature: remediation
title: The image job, flai check's agent.image, and flai image take the images of an agent's named container harness
status: cancelled
parent: S-0995
owner: alex
created: 2026-12-17T08:34:21Z
updated: 2026-12-17T14:59:39Z
transitions:
  - to: cancelled
    at: 2026-12-17T14:59:39Z
    by: agent-S-0995
stream: S-0995
tags: [flai, images]
touches: [flai/internal/agentimage/agentimage.go, flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/check/image.go, flai/internal/check/image_test.go, flai/cmd/image.go, flai/cmd/image_test.go, docs/users/flai-reference.md]
after: [T-4192, T-4194]
---
# T-4195 The image job, flai check's agent.image, and flai image take the images of an agent's named container harness

## Work

Second layer: it waits for T-4194, whose resolver form of `agentimage.Needed` and config resolver it calls, and for T-4192, whose helper in `flai/internal/serve/agents_harness.go` resolves a story's agent in `serve`.

Move every caller of `agentimage.Needed` to the resolver form, and remove the old form from `flai/internal/agentimage/agentimage.go`:

- `judgeProjectImages` in `flai/internal/serve/imagejob.go` resolves through the project's `AgentConfig`, so `flai serve`'s image job makes the images of a story on `Sandbox`.
- `HostImages` and `AgentImage` in `flai/internal/check/image.go` stop looking up `Harnesses[config.ContainerHarness]` by key and resolve each agent's harness name with T-4194's config resolver, so `flai check`'s `agent.image` judges `Sandbox`'s images.
- `flai/cmd/image.go`'s `flai image status`, `ensure`, and `build` resolve the same way, so `flai image ensure` builds an image for an agent on `Sandbox`.

Change the help text of `flai image` and `flai image status` from "on the container harness" to "on a harness of type container", and regenerate `docs/users/flai-reference.md` with `make flai-reference`.

## Done when

- A test in `flai/internal/serve/imagejob_test.go` lists `Sandbox`'s image for a ready story on `Sandbox`.
- A test in `flai/internal/check/image_test.go` reports `agent.image` for a missing image of `Sandbox`, and nothing for an agent on a named claude-code harness.
- A test in `flai/cmd/image_test.go` has `flai image status` list `Sandbox`'s image.
- `grep -rn "Harness == harness.Container\|Harness != harness.Container" flai/internal flai/cmd` finds no comparison of an unresolved agent's harness name.
- `flai test` on the files this task changed passes, `TestReferenceIsCurrent` among them.

## Notes
- 2026-12-17T14:59:39Z: moved to cancelled: Folded into T-4194: changing agentimage.Needed's signature breaks its callers' build, so T-4194 could not close green without T-4195's call sites.
