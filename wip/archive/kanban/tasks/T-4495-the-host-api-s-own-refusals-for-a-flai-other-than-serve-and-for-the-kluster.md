---
id: T-4495
type: task
nature: improvement
title: The host API's own refusals for a flai other than serve and for the kluster carry Start the cluster or Turn on checks
status: done
parent: S-1035
owner: alex
created: 2026-12-23T21:01:50Z
updated: 2026-12-24T18:47:10Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:55Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T18:08:55Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T18:47:10Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/internal/hostapi/components.go, flai/internal/hostapi/components_test.go, flai/internal/hostapi/images.go, flai/internal/hostapi/images_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go]
after: [T-4403]
usage:
  source: log
  seconds: 2295
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 354
      output: 26304
      cache_read: 5484524
      cache_write: 225713
      cost: 2.9861
---
# T-4495 The host API's own refusals for a flai other than serve and for the kluster carry Start the cluster or Turn on checks

## Work

Carry the actions of rows B29, B30, and B32, which TH-1582 group 2d added to this story, in the refusal's data as T-4403 does:

- `noComponentServers` (`components.go`), `noImageJobs` (`images.go`), `noAssistant` (`assistant.go`), and `noKlusterJobs`, `noDeployJobs`, and `klusterChecksDo` (`kluster.go`) (B29): words that say a flai other than serve answered and that serve answers the same method, with no command to run in a shell.
- `klusterDeployments` in `kluster.go` (B30): `kluster.up`.
- `klusterChecksDo` (B32): `settings.action` for `checks`.

The `flai stream open` step in `components.go` is S-1043's.

## Done when

- [ ] Each refusal carries its actions or its new words, and the tests named in the touches find them.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. Second layer: it reuses the refusal data T-4403 writes.
