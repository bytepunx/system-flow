---
id: T-3830
type: task
nature: improvement
title: config.Save writes the host configuration 0600, and Load narrows an existing group- or other-readable one
status: done
parent: S-0908
owner: alex
created: 2026-12-09T05:05:03Z
updated: 2026-12-09T05:21:23Z
transitions:
  - to: ready
    at: 2026-12-09T05:10:57Z
    by: agent-S-0908
  - to: in-progress
    at: 2026-12-09T05:10:58Z
    by: agent-S-0908
  - to: done
    at: 2026-12-09T05:21:23Z
    by: agent-S-0908
stream: S-0908
tags: [flai, security]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go]
usage:
  source: log
  seconds: 625
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 1889
      cache_read: 1096814
      cache_write: 29807
      cost: 0.4956
---
# T-3830 config.Save writes the host configuration 0600, and Load narrows an existing group- or other-readable one

## Work

`flai/internal/config/config.go`, `Save`: replace `os.Chmod(tmpName, 0o644)` with `0o600`, so the file renamed over `~/.flai/config.json` is the operator's alone, as the dashboard token, the kubeconfig, and the agent configuration already are. The rename replaces an existing file's mode with the temporary file's, so every `Save` from then on writes it 0600.

A configuration written 0644 before this change stays readable until its next `Save`. In `Load`, when the file exists, is owned by the current user, and grants any group or other permission, narrow it to 0600 with `os.Chmod`; a failure to narrow is logged at warn and does not fail the read. Skip it on Windows, where the mode bits do not apply. If the operator answers on the plan's thread that `Load` should not change a file's mode, drop this half and keep only `Save`.

Leave `os.MkdirAll(..., 0o755)` for the folder as it is: the folder holds files other than the configuration, and its mode is outside I-0417.

Tests in `flai/internal/config/config_test.go`, skipped on Windows:

- `Save` to a new path leaves the file at mode 0600.
- `Save` over an existing file at 0644 leaves it at 0600: the reproduction of I-0417.
- `Load` of a file at 0644 leaves it at 0600 and returns the configuration.

Waits for nothing: it is the first layer.

## Done when

- `Save` writes the configuration file with mode 0600, over a new or an existing file.
- `Load` narrows an existing group- or other-readable configuration it owns to 0600, unless the operator declined it on the plan's thread.
- The three tests pass with `flai test flai/internal/config`, and the lint is clean.

## Notes
