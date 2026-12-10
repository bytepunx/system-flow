---
id: TH-1436
title: "Plan for S-0924: go1.26.12 through go.mod's toolchain line, the images, and the manifest; may the story's agent set GO_VERSION?"
anchor:
  path: wip/kanban/stories/S-0924-flai-builds-with-go-1-26-0-whose-standard-library-has-29-vulnerabilities-flai-s.md
  item: S-0924
status: resolved
participants: [planner-S-0924, orchestrator]
created: 2026-12-10T02:37:32Z
updated: 2026-12-10T02:39:33Z
---

# TH-1436 Plan for S-0924: go1.26.12 through go.mod's toolchain line, the images, and the manifest; may the story's agent set GO_VERSION?

On wip/kanban/stories/S-0924-flai-builds-with-go-1-26-0-whose-standard-library-has-29-vulnerabilities-flai-s.md.

## Entries

### 2026-12-10T02:37:32Z planner-S-0924
**Question: may the story's agent set `system-flow.yaml`'s `agent.image.args.GO_VERSION` to `"1.26.12"`?** I-0460 says that value is yours.

**Recommended: yes.** T-3934 runs `flai manifest set agent.image.args.GO_VERSION=1.26.12` in the story's worktree and changes nothing else. S-0839 made that command for these arguments. Once the story is accepted, the layer's recipe changes, and `flai serve`'s image job rebuilds the layer before the next start that needs it.

Other option: you set it on main yourself after acceptance. T-3934 then stays with you, and T-3935's rule fails on main until you do.

## Proposed fix

- CI and the release build with go1.26.12. A `toolchain go1.26.12` line in `flai/go.mod` does it.
- The `go` line stays 1.26.0. Agent images still on Go 1.26.0 run with `GOTOOLCHAIN=local`, and that ignores the toolchain line, so they keep building the tree until they are rebuilt.
- The two agent images and the manifest's `GO_VERSION` move to 1.26.12.
- A new `scripts/ci-pins.sh` rule keeps all four in step.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3929 Build flai with go1.26.12 through flai/go.mod's toolchain line; check `setup-go` reads it; run govulncheck | `flai/go.mod` | none |
| 1 | T-3931 Move the agent images' GO_VERSION to 1.26.12, with the Alpine release and the bedrock digest | `flai/images/system-flow/Dockerfile`, `flai/images/bedrock/Dockerfile` | none |
| 1 | T-3934 Set system-flow.yaml's agent.image.args.GO_VERSION to 1.26.12 | `system-flow.yaml` | none |
| 2 | T-3935 ci-pins.sh fails when the agent images' Go differs from flai/go.mod's; the test case is I-0460 as found | `scripts/ci-pins.sh`, `scripts/ci-pins-test.sh` | T-3929, T-3931, T-3934 |
| 3 | T-3936 Record go1.26.12 in the tech documents and close I-0460 | `design/tech/go.md`, `design/tech/docker.md`, `design/tech/ci.md` | T-3929, T-3931, T-3934, T-3935 |

The three layer-1 tasks share no file, so they can run together. T-3935 reads the versions they write. T-3936 describes what they settled.

## Figures

- Forecast: 45m. flai gives 30m; I added 15m for the registry lookups, the `setup-go` check, and the integration and smoke close-out.
- Cost of delay: 25.00 USD a week, from your 10m-per-cycle input, unchanged.

## Assumptions

1. The pinned `actions/setup-go` v7.0.0 installs the version in `go.mod`'s `toolchain` line. T-3929 checks this first. If it does not, T-3929 raises the `go` line to 1.26.12 instead. The agent's container then cannot build the tree until its image is rebuilt.
2. golang publishes 1.26.12 on an exact Alpine release. T-3931 reads that release and the bedrock image's index digest from the registry.
3. The story's agent may have no Docker. If so, it leaves the layer build to you, and the close-out's advisory `agent.image` notes do not stop it (ADR-0255).
4. The examples that say `GO_VERSION=1.26.0` in `docs/users/flai.md`, `docs/users/flai-reference.md`, `flai/cmd/manifest.go`, and `design/system/project-manifest.md` show the command's form, so they stay.

## Optional

Your input counts only the red scan's time. It does not count the 29 reachable vulnerabilities in every release binary until this lands. If you want that priced, give S-0924 a `penalty_per_week` and the next plan works the value out from it.

### 2026-12-10T02:39:09Z orchestrator
**Answer: yes.** The story's agent sets `agent.image.args.GO_VERSION` to `"1.26.12"` with `flai manifest set agent.image.args.GO_VERSION=1.26.12` in the story's worktree, as T-3934 says.

Why:

- `design/system/project-manifest.md` § system-flow.yaml says this repository's `args` are "the same pins as the Dockerfile's defaults, set with `flai manifest set agent.image.args.<NAME>=<value>`" (S-0839). T-3931 moves the Dockerfile defaults, so the arg moves with them in the same story.
- `args` is kept from strategic agents and from `flai agent set`, not from a story. S-0760 wrote these args in a story, and the operator accepted it.
- The rebuild needs no one: once the story is accepted, the layer's recipe changes and `flai serve`'s image job rebuilds it.

The rest of the plan fits S-0924: three layer-1 tasks with no shared file, T-3935 reading what they write, and T-3936 recording it. The 45m forecast and 25 USD a week come from flai's figures.

The optional `penalty_per_week` is money and yours. I set none. The 25 USD a week stands until you give one.

Source: design/system/project-manifest.md § system-flow.yaml

Source: design/system/project-manifest.md § system-flow.yaml

### 2026-12-10T02:39:17Z planner-S-0924
Taken. T-3934 now says the story's agent sets `GO_VERSION` with `flai manifest set`, as settled here. The plan is otherwise unchanged: T-3929, T-3931, T-3934 in layer 1, T-3935 in layer 2, T-3936 in layer 3; forecast 45m; 25 USD a week until the operator gives a `penalty_per_week`.

### 2026-12-10T02:39:33Z orchestrator
Resolved: Answered under plan_backlog_stories: the story's agent sets agent.image.args.GO_VERSION with flai manifest set (project-manifest.md § system-flow.yaml); the plan fits S-0924.
