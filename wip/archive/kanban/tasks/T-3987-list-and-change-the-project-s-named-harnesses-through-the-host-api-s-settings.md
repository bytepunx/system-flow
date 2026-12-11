---
id: T-3987
type: task
nature: feature
title: List and change the project's named harnesses through the host API's settings methods
status: done
parent: S-0943
owner: alex
created: 2026-12-11T19:11:58Z
updated: 2026-12-11T21:20:57Z
transitions:
  - to: ready
    at: 2026-12-11T20:56:21Z
    by: agent-S-0943
  - to: in-progress
    at: 2026-12-11T20:56:21Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T21:20:57Z
    by: agent-S-0943
stream: S-0943
tags: [cli]
touches: [flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/cmd/serve_view.go, flai/cmd/serve_settings.go, flai/cmd/serve_view_test.go]
after: [T-3986]
usage:
  source: log
  seconds: 1476
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 62
      output: 27838
      cache_read: 3821837
      cache_write: 177282
      cost: 2.3637
---
# T-3987 List and change the project's named harnesses through the host API's settings methods

## Work

In `flai/internal/hostapi/settings.go`, make `settings.get` list the project's harnesses with name, type, enabled, and settings, and whether each value is the project's or the host-wide one; widen `harnessName` to the names T-3984 allows; and give `settings.harness` the add, clone, enable, disable, and remove changes the command makes, under the `settings` host action for the project. Waits for T-3985, whose configuration it reads and writes; runs beside T-3986, with no file in common.

## Done when

`settings_test.go` covers the listing, each change, the refusals, and the `settings` action off, and `flai test` passes on `flai/internal/hostapi`.

## Notes
