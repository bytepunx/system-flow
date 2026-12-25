---
id: T-4435
type: task
nature: improvement
title: A host API method pushes a story's branch to the forge, behind the forge host action
status: done
parent: S-1042
owner: alex
created: 2026-12-23T04:00:33Z
updated: 2026-12-24T23:47:05Z
transitions:
  - to: ready
    at: 2026-12-24T23:18:11Z
    by: agent-S-1042
  - to: in-progress
    at: 2026-12-24T23:18:12Z
    by: agent-S-1042
  - to: done
    at: 2026-12-24T23:47:05Z
    by: agent-S-1042
stream: S-1042
tags: [cli]
touches: [flai/internal/hostapi/forge_push.go, flai/internal/hostapi/forge_push_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts]
usage:
  source: log
  seconds: 1733
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1271
      output: 23153
      cache_read: 5710433
      cache_write: 221784
      cost: 3.0027
---
# T-4435 A host API method pushes a story's branch to the forge, behind the forge host action

## Work

Criteria 1 and 4 (the method, refused and run). It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the write spec `forge.push`, params `{id}`, in a new `flai/internal/hostapi/forge_push.go`, and register its table in `writeTables` (`action_spec.go`) or `writes_methods.go`, as the other tables are. Its `action` is `ActionForge`. Its `build` validates a story ID and refuses, with a `Rule` error naming `acceptance.mode`, a project not under pull-request acceptance (read the manifest as `forgeAcceptance` in `writes_spec.go` does); it runs `flai forge push S-nnnn` (`flai/cmd/forge.go`, `serve.PushStory`). The answer is the forge state `flai forge push --json` prints; a skipped or failed push (exit 1) is answered as the other writes answer a refusal with its reason.
- Add the constructor `actions.PushStory(story)` in `flai/internal/actions/action.go`: method `forge.push`, params `{"id": story}`, label `Push to the forge`, followed through run.status (`FollowRun`), no confirm. Add it to `Examples()` and its test.
- Add `forge.push` to the contract test's `needs` (`forge`), and to `REQUIRED_METHODS` and `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, as S-1040 added `settings.checks_move` (release: the next flai patch after the newest `flai/v*` tag and after what `METHOD_RELEASES` already names unpublished).

## Done when

- Tests in `forge_push_test.go` cover a push run, local acceptance refused, a bad ID refused, and the host action off refused.
- `actions.PushStory` is in `Examples()`, and the contract test passes with it.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043; revised by agent-S-1042: the action constructor moves here from T-4436, since the contract test checks every example's method, and T-4480 serves the action.
