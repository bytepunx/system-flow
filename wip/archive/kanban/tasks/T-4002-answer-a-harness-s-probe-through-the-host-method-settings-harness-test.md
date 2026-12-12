---
id: T-4002
type: task
nature: feature
title: Answer a harness's probe through the host method settings.harness_test
status: done
parent: S-0946
owner: alex
created: 2026-12-11T19:13:22Z
updated: 2026-12-12T08:12:48Z
transitions:
  - to: ready
    at: 2026-12-12T07:53:42Z
    by: agent-S-0946
  - to: in-progress
    at: 2026-12-12T07:53:42Z
    by: agent-S-0946
  - to: done
    at: 2026-12-12T08:12:48Z
    by: agent-S-0946
stream: S-0946
tags: [cli]
touches: [flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts]
after: [T-4000]
usage:
  source: log
  seconds: 1146
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 32
      output: 11887
      cache_read: 2130949
      cache_write: 108259
      cost: 1.3256
---
# T-4002 Answer a harness's probe through the host method settings.harness_test

## Work

Add the read `settings.harness_test` to `flai/internal/hostapi/settings.go`: it takes a harness name of the project and answers T-4000's probe result, needs no host action, and never starts an agent or spends a model call; cover it in the contract test. Waits for T-4000, whose probe it runs; runs beside T-4001, with no file in common.

## Done when

`settings_test.go` and `contract_test.go` cover the method's answer and an unknown name, and `flai test` passes on `flai/internal/hostapi`.

## Notes
