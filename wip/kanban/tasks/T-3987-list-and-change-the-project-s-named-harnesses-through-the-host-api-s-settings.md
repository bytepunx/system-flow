---
id: T-3987
type: task
nature: feature
title: List and change the project's named harnesses through the host API's settings methods
status: backlog
parent: S-0943
owner: alex
created: 2026-12-11T19:11:58Z
updated: 2026-12-11T19:11:58Z
transitions: []
stream: S-0943
tags: [cli]
touches: [flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go]
after: [T-3985]
---
# T-3987 List and change the project's named harnesses through the host API's settings methods

## Work

In `flai/internal/hostapi/settings.go`, make `settings.get` list the project's harnesses with name, type, enabled, and settings, and whether each value is the project's or the host-wide one; widen `harnessName` to the names T-3984 allows; and give `settings.harness` the add, clone, enable, disable, and remove changes the command makes, under the `settings` host action for the project. Waits for T-3985, whose configuration it reads and writes; runs beside T-3986, with no file in common.

## Done when

`settings_test.go` covers the listing, each change, the refusals, and the `settings` action off, and `flai test` passes on `flai/internal/hostapi`.

## Notes
