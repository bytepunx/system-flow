---
id: T-3821
type: task
nature: remediation
title: Close I-0440 saying the save and flai check now refuse a harness flai cannot start
status: done
parent: S-0918
owner: alex
created: 2026-12-09T00:37:47Z
updated: 2026-12-09T01:53:29Z
transitions:
  - to: ready
    at: 2026-12-09T01:53:16Z
    by: agent-S-0918
  - to: in-progress
    at: 2026-12-09T01:53:16Z
    by: agent-S-0918
  - to: done
    at: 2026-12-09T01:53:29Z
    by: agent-S-0918
stream: S-0918
tags: [issues]
touches: [design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md, design/issues/summary.md]
after: [T-3819, T-3820]
usage:
  source: log
  seconds: 13
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 1651
      cache_read: 854450
      cache_write: 21897
      cost: 0.3334
---
# T-3821 Close I-0440 saying the save and flai check now refuse a harness flai cannot start

## Work

Close I-0440 with `flai issue close I-0440 --reason "<reason>"`, the reason naming the check `validate` in `flai/internal/manifest/agent.go` now makes, the paths it covers (`flai check`, `flai manifest set`, `flai agent set`, `flai edit`, the host API's `settings.manifest`), and the tests T-3819 added. It writes the issue file and `design/issues/summary.md`.

Waits for T-3819, whose tests show the cause no longer occurs, and T-3820, so the issue closes once the fix is described.

## Done when

- I-0440's status is closed with that reason, and `design/issues/summary.md` no longer lists it.
- The story's two criteria are ticked with `flai criteria tick`.

## Notes
