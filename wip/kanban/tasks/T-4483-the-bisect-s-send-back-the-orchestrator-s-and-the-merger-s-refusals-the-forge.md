---
id: T-4483
type: task
nature: improvement
title: The bisect's send-back, the orchestrator's and the merger's refusals, the forge merge refusals, and the resolve job's refusals carry their actions
status: done
parent: S-1034
owner: alex
created: 2026-12-23T20:56:49Z
updated: 2026-12-24T17:37:23Z
transitions:
  - to: ready
    at: 2026-12-24T16:55:03Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:55:03Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:37:23Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/mergequeue/bisect.go, flai/internal/mergequeue/bisect_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go]
after: [T-4397]
usage:
  source: log
  seconds: 2540
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 632
      output: 33285
      cache_read: 8864160
      cache_write: 317162
      cost: 4.2655
---
# T-4483 The bisect's send-back, the orchestrator's and the merger's refusals, the forge merge refusals, and the resolve job's refusals carry their actions

## Work

Carry the actions of the inventory rows TH-1582 group 2c added to this story whose files it did not touch (`design/system/flaiover-dashboard.md` § Actions a message carries):

- `failingText` and `sentBackText` in `flai/internal/mergequeue/bisect.go` (A31): `verify.run` and `queue.add` for the operator. The agent's steps keep their words.
- `orchestrateOn` in `flai/internal/serve/orchestrate_hold.go` (B52): `settings.action` for `orchestrate`.
- `mergerCheckFor` and `rebaseMergeOff` in `flai/internal/serve/merger.go` (B53, B54): `settings.action` for `template-upgrade` or `rebase-merge`, and `upgrade.start`.
- `adapter`, `RequestMerge`, `find`, and `answer` in `flai/internal/serve/forgemerge.go` (B85, B86): `settings.action` for `forge`, then `accept.run`.
- `resolveRefusal` and `rebase` in `flai/internal/serve/resolvejob.go` (B58, B59): words that say what happened and name no command for the operator; B59's `flai stream sync` stays for the story's agent. The `flai stream open` steps are S-1043's.

Use the constructors T-4397 writes; add `upgrade.start` there if it is missing.

## Done when

- [ ] Each function above returns or writes its actions with the right method and parameters, and the operator's words name no command.
- [ ] Tests in each file's `_test.go` find each action.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2c. `resolvejob.go` is changed by S-1031 and S-1043 too; a trial merge judges it.
