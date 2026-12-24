---
id: T-4493
type: task
nature: improvement
title: flai verify's, stream's, kluster's, and test's refusals carry Turn on the merge queue, Start the story, Deploy, or Save the schedule in their output
status: done
parent: S-1035
owner: alex
created: 2026-12-23T21:01:38Z
updated: 2026-12-24T18:47:01Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:54Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T18:08:54Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T18:47:01Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/stream.go, flai/cmd/stream_open_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/actions/refusal_settings.go]
after: [T-4404]
usage:
  source: log
  seconds: 2287
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 481
      output: 35739
      cache_read: 7451836
      cache_write: 306677
      cost: 4.0572
---
# T-4493 flai verify's, stream's, kluster's, and test's refusals carry Turn on the merge queue, Start the story, Deploy, or Save the schedule in their output

## Work

Carry the actions of rows B17–B19, B21, and B22, which TH-1582 group 2d added to this story, in the output the host API reads, the way T-4404 does for `flai accept`:

- `queueOff` in `flai/cmd/verify.go` (B18): `settings.action` for `merge-queue`.
- `newStreamOpenCmd` in `flai/cmd/stream.go` (B19): `story.start` for the story.
- `newKlusterDeployCmd`, `newKlusterExecCmd`, and `klusterAgentEnv` in `flai/cmd/kluster.go` (B21): `kluster.deploy` for the story.
- `manualTiers` in `flai/cmd/test.go` (B22): `settings.manifest` for the tier's schedule.

The `flai stream open` step of B17, B19, and B21 is S-1043's, which adds its method; leave its words. The CLI's own words for a shell user stay.

## Done when

- [ ] Each refusal emits its actions with the right method and parameters, and the tests named in the touches find them.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. Second layer: it reuses how T-4404 emits actions. S-1043 changes `verify.go` and `stream.go` too; a trial merge judges them.
