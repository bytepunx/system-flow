---
id: T-3717
type: task
nature: feature
title: "flai answers paths.complete: the repository's paths under what is typed"
status: done
parent: S-0872
owner: alex
created: 2026-12-05T19:53:18Z
updated: 2026-12-05T20:22:03Z
transitions:
  - to: ready
    at: 2026-12-05T19:53:41Z
    by: agent-S-0872
  - to: in-progress
    at: 2026-12-05T19:53:42Z
    by: agent-S-0872
  - to: done
    at: 2026-12-05T20:22:03Z
    by: agent-S-0872
stream: S-0872
tags: []
touches: [flai/internal/hostapi/paths.go, flai/internal/hostapi/paths_test.go, flai/internal/hostapi/hostapi.go, design/system/flaiover-dashboard.md, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
usage:
  source: log
  seconds: 1701
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 72
      output: 386
      cache_read: 3928468
      cache_write: 222657
      cost: 1.6196
---
# T-3717 flai answers paths.complete: the repository's paths under what is typed

## Work

Add a read-only host method, `paths.complete`, in a new `flai/internal/hostapi/paths.go`, registered in `MethodsFor` (`hostapi.go`) beside `docMethods()`. It takes `{prefix, limit}` and answers the entries one level below the folder `prefix` names whose names start with the rest of `prefix`, case-insensitively: folders first, each ending in `/`, then files, each sorted by name, at most `limit` (default 20), with `truncated` when more matched. It lists what `git ls-files --cached --others --exclude-standard` lists in the project's main checkout, so ignored files such as `node_modules` or `.flai-cache` never appear, and refuses a prefix that is absolute or climbs out with `..` as a bad argument. Document the method in `design/system/flaiover-dashboard.md` where the host methods the dashboard asks are described.

It waits for no task: it is the first layer.

## Done when

- `paths.complete` answers `{prefix: "flai/c"}` with `flai/cmd/` among its entries, and `{prefix: "flai/cmd/hostapi"}` with `flai/cmd/hostapi.go`, in a test against a fixture git repository with an ignored folder that never appears.
- A bad prefix is refused as a bad argument.
- `flai test` passes on the paths it changed.

## Notes
