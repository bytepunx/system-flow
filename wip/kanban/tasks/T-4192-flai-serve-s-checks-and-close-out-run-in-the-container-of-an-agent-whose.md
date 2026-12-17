---
id: T-4192
type: task
nature: remediation
title: flai serve's checks and close-out run in the container of an agent whose harness is of type container under any name
status: done
parent: S-0995
owner: alex
created: 2026-12-17T08:33:56Z
updated: 2026-12-17T15:14:28Z
transitions:
  - to: ready
    at: 2026-12-17T15:00:03Z
    by: agent-S-0995
  - to: in-progress
    at: 2026-12-17T15:00:04Z
    by: agent-S-0995
  - to: done
    at: 2026-12-17T15:14:28Z
    by: agent-S-0995
stream: S-0995
tags: [flai, serve]
touches: [flai/internal/serve/agents_harness.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go]
usage:
  source: log
  seconds: 863
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 46
      output: 301
      cache_read: 1942059
      cache_write: 167197
      cost: 0.8549
---
# T-4192 flai serve's checks and close-out run in the container of an agent whose harness is of type container under any name

## Work

First layer: it waits for no task.

Write tests first that reproduce I-0470: a project whose harnesses list one named `Sandbox` of type container, with images of its own, and a story whose agent names `harness: Sandbox`. Today `checksContainerOf` (`flai/internal/serve/checks.go`) and `verifyPass.containerAgentOf` (`flai/internal/serve/verifyjob_container.go`) compare the agent's harness name with `harness.Container`, so both answer nil and the story's checks and close-out run on the host.

Add one helper beside `harnessFor` in `flai/internal/serve/agents_harness.go` that resolves an agent's harness name as the start does (`resolveHarness`, then `on`), and answers the agent typed `container` and the `AgentConfig` of the named harness when its type is container, or nothing for any other type, an agent with no harness, `none`, or a name that does not resolve. Use it in both sites, and pass the named harness's `AgentConfig` on to `containerImageAsked` and `containerImage`, so the image, network, and login come from `Sandbox`'s entry rather than from the host-wide `container` one. An agent that names `container` itself keeps working as before.

If a caller of `containerAgentOf` (`verifyjob.go`, `statejob.go`, `autoresolve.go`) needs a change to pass the config, make it and say so in the narrative.

## Done when

- A test in `flai/internal/serve/checks_test.go` gives a story on `Sandbox` a checks container whose image is `Sandbox`'s, and a story on a named harness of type claude-code none.
- A test in `flai/internal/serve/verifyjob_test.go` gives a story on `Sandbox` a container close-out, with `Sandbox`'s image.
- The existing tests of a story on `container` still pass.
- `flai test` on the files this task changed passes.

## Notes
