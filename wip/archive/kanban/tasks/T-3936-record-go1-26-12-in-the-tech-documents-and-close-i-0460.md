---
id: T-3936
type: task
nature: remediation
title: Record go1.26.12 in the tech documents and close I-0460
status: done
parent: S-0924
owner: alex
created: 2026-12-10T02:37:01Z
updated: 2026-12-10T04:13:57Z
transitions:
  - to: ready
    at: 2026-12-10T04:13:36Z
    by: agent-S-0924
  - to: in-progress
    at: 2026-12-10T04:13:36Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T04:13:57Z
    by: agent-S-0924
stream: S-0924
tags: [cli, security]
touches: [design/tech/go.md, design/tech/docker.md, design/tech/ci.md]
after: [T-3929, T-3931, T-3934, T-3935]
usage:
  source: log
  seconds: 21
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 4851
      cache_read: 1398002
      cache_write: 49896
      cost: 0.742
---
# T-3936 Record go1.26.12 in the tech documents and close I-0460

## Work

Say what the earlier tasks settled, in the present tense:

- `design/tech/go.md`: the Version row names go1.26.12 and the `flai/go.mod` line that pins it; bump `updated`.
- `design/tech/docker.md`: the bedrock and project-layer descriptions name Go 1.26.12 and the Alpine release T-3931 chose, in place of 1.26.0 and the "golang ships 1.26.0 on Alpine 3.23" note; bump `updated`.
- `design/tech/ci.md`: the `govulncheck` row and the `vulnerability-scan.yml` row say which `flai/go.mod` line `setup-go` reads, and the `scripts/ci-pins.sh` paragraph names T-3935's rule; bump `updated`.

Leave the measurements in `design/system/server-performance.md` and `design/experiments/` as they are: they record the Go they ran on.

Then close the issue with `flai issue close I-0460 --reason "<what fixed it>"`, naming go1.26.12 in `flai/go.mod`, the two Dockerfiles and the manifest's `GO_VERSION`, the `govulncheck` result T-3929 recorded, and T-3935's rule.

It waits for T-3929, T-3931, T-3934, and T-3935, because it describes the line, the Alpine release, and the rule they write, and closes the issue only once all of them are done.

## Done when

- The three tech documents name go1.26.12 and no longer say the build uses Go 1.26.0.
- I-0460 is closed with a reason that says what fixed it.
- The markdown lint passes on the three documents.

## Notes
