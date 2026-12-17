---
id: T-4164
type: task
nature: remediation
title: The manifest design says flai agent set keeps the agent block's place and comments, and I-0468 is closed
status: backlog
parent: S-0994
owner: alex
created: 2026-12-17T08:31:14Z
updated: 2026-12-17T08:31:19Z
transitions: []
stream: S-0994
tags: [flai, manifest, docs]
touches: [design/system/project-manifest.md, design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md]
after: [T-4157]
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
