---
id: T-3997
type: task
nature: improvement
title: Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider
status: backlog
parent: S-0945
owner: alex
created: 2026-12-11T19:12:57Z
updated: 2026-12-11T19:12:57Z
transitions: []
stream: S-0945
tags: [cli]
touches: [flai/cmd/serve_provider.go, flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go]
after: [T-3995]
---
# T-3997 Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider

## Work

Give `flai serve agent harness` the flags `--api`, `--base-url`, `--key-env`, and `--model alias=name`; delete `flai/cmd/serve_provider.go` and its registration; carry the provider fields in `settings.harness` and `settings.get`'s harnesses, with `key set` or not as the Providers section showed it; and remove `settings.provider`. Waits for T-3995, whose fields it writes; runs beside T-3996, with no file in common.

## Done when

Tests cover the flags, the host API's provider fields, and the removed command and method, and `flai test` passes on `flai/cmd` and `flai/internal/hostapi`.

## Notes
