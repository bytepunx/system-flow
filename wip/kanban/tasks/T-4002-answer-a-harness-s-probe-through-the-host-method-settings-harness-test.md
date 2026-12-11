---
id: T-4002
type: task
nature: feature
title: Answer a harness's probe through the host method settings.harness_test
status: backlog
parent: S-0946
owner: alex
created: 2026-12-11T19:13:22Z
updated: 2026-12-11T19:13:22Z
transitions: []
stream: S-0946
tags: [cli]
touches: [flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/contract_test.go]
after: [T-4000]
---
# T-4002 Answer a harness's probe through the host method settings.harness_test

## Work

Add the read `settings.harness_test` to `flai/internal/hostapi/settings.go`: it takes a harness name of the project and answers T-4000's probe result, needs no host action, and never starts an agent or spends a model call; cover it in the contract test. Waits for T-4000, whose probe it runs; runs beside T-4001, with no file in common.

## Done when

`settings_test.go` and `contract_test.go` cover the method's answer and an unknown name, and `flai test` passes on `flai/internal/hostapi`.

## Notes
