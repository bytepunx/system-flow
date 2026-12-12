---
id: T-4000
type: task
nature: feature
title: Probe a named harness's settings by its type and answer each check passed, failed with its fix, or skipped
status: done
parent: S-0946
owner: alex
created: 2026-12-11T19:13:15Z
updated: 2026-12-12T07:53:20Z
transitions:
  - to: ready
    at: 2026-12-12T07:31:43Z
    by: agent-S-0946
  - to: in-progress
    at: 2026-12-12T07:31:43Z
    by: agent-S-0946
  - to: done
    at: 2026-12-12T07:53:20Z
    by: agent-S-0946
stream: S-0946
tags: [cli]
touches: [flai/internal/harness/probe.go, flai/internal/harness/probe_test.go]
usage:
  source: log
  seconds: 1297
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 37
      output: 13854
      cache_read: 2483561
      cache_write: 126173
      cost: 1.545
---
# T-4000 Probe a named harness's settings by its type and answer each check passed, failed with its fix, or skipped

## Work

Write `flai/internal/harness/probe.go`: given a project's named harness, run the checks its type takes, each with no model call: the program found on `PATH` and answering its version; the arguments accepted where the program can say; `flai guard` reachable when the guard is flai's; the image present for a `container` harness (`docker image inspect`); and, when it carries a provider, `key_env` set in the environment and `base_url` parsed. Each check answers passed, failed with what is wrong and the setting that fixes it, or skipped with why. Commands run through an injectable runner so the tests need no real program. First layer: it reads only what S-0943 and S-0945 put on main.

## Done when

`probe_test.go` covers each check's three outcomes for each type with a fake runner, and `flai test` passes on `flai/internal/harness`.

## Notes
