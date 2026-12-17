---
id: T-4164
type: task
nature: remediation
title: The manifest design says flai agent set keeps the agent block's place and comments, and I-0468 is closed
status: done
parent: S-0994
owner: alex
created: 2026-12-17T08:31:14Z
updated: 2026-12-17T14:19:45Z
transitions:
  - to: ready
    at: 2026-12-17T14:19:18Z
    by: agent-S-0994
  - to: in-progress
    at: 2026-12-17T14:19:30Z
    by: agent-S-0994
  - to: done
    at: 2026-12-17T14:19:45Z
    by: agent-S-0994
stream: S-0994
tags: [flai, manifest, docs]
touches: [design/system/project-manifest.md, design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md, design/issues/summary.md]
after: [T-4157]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 1948
      cache_read: 1311869
      cache_write: 37077
      cost: 0.598
---
# T-4164 The manifest design says flai agent set keeps the agent block's place and comments, and I-0468 is closed

## Work

Second layer: it waits for T-4157, since it describes the behaviour T-4157 builds and closes the issue on it. It runs beside T-4162: they share no path.

In `design/system/project-manifest.md`, in the `agent` paragraph that says `flai agent set` and `flai agent clear` each rewrite the `agent:` block alone, add one sentence: the block keeps its place in the file and the comments on and around it, and a field that says what it did keeps its line. Bump `updated`.

Close the issue with `flai issue close I-0468 --reason "<what fixed it>"`, naming `WriteAgent`'s in-place rewrite through `setKey` and `mapLines` and the test that reproduces it.

## Done when

- `design/system/project-manifest.md` says it, and the markdown lint passes on it.
- I-0468 is closed with that reason, and `flai check --strict` passes.

## Notes
