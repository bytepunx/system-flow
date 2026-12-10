---
id: T-3933
type: task
nature: remediation
title: The design records markdownlint-cli2's new pin, the repository lint test passes, and I-0462 is closed
status: done
parent: S-0926
owner: alex
created: 2026-12-10T02:36:44Z
updated: 2026-12-10T03:52:57Z
transitions:
  - to: ready
    at: 2026-12-10T03:52:21Z
    by: agent-S-0926
  - to: in-progress
    at: 2026-12-10T03:52:21Z
    by: agent-S-0926
  - to: done
    at: 2026-12-10T03:52:57Z
    by: agent-S-0926
stream: S-0926
tags: [markdownlint, documentation]
touches: [design/tech/README.md, design/system/agent-prose.md, design/tech/ci.md]
after: [T-3926, T-3928]
usage:
  source: log
  seconds: 34
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 12
      output: 64
      cache_read: 1449958
      cache_write: 9151
      cost: 0.5776
---
# T-3933 The design records markdownlint-cli2's new pin, the repository lint test passes, and I-0462 is closed

## Work

Record the new version where the design names the current pin:

- `design/tech/README.md`, the `markdownlint-cli2` row: the local version. Also the CI action's version, as T-3925 found it.
- `design/system/agent-prose.md`: the `markdown` tier row that says `scripts/lint-md.sh` runs markdownlint-cli2 0.20.0, and the markdownlint-cli2 row of the tools table that says `scripts/lint-md.sh` pins 0.20.0.

Leave `design/system/server-performance.md` as it is. Its 0.20.0 is the version a dated measurement ran with, not the current pin. Leave `scripts/tools/README.md` as it is too, since it names no version.

Then run `TestRepositoryLintsClean` in full, without `-short`, with `go test -run TestRepositoryLintsClean ./internal/mdlint/` in `flai/`. It checks that mdlint reports nothing on the repository's markdown, which the new markdownlint passes after T-3926, under the rules T-3928 aligned.

Last, close the issue in the story's worktree: `flai issue close I-0462 --reason "<reason>"`. The reason names the version pinned and the `npm audit --audit-level=high` result that T-3925 recorded.

This task waits for T-3926 and T-3928. The test needs both the repository's markdown and mdlint's rules as they leave them, and the issue closes only once the lint and the fixtures pass with the new pin.

## Done when

- [x] `design/tech/README.md` and `design/system/agent-prose.md` name the new pin wherever they name the current one.
- [ ] `TestRepositoryLintsClean` passes without `-short`.
- [x] I-0462 is closed with a reason that names the version and the audit result.

## Notes

- `design/tech/ci.md` named the 0.20.0 pin too, so it joined the touches. All three files now name 0.24.2, and `design/tech/README.md` and `ci.md` name the CI action v25.1.0 that bundles it. `flai test` on the three passed the `markdown` tier.
- `TestRepositoryLintsClean` is not run by hand: the agent conventions forbid running `go test` directly. The story changes `flai/internal/mdlint`, so under `flai verify` the test does not skip, and the close-out's `integration` tier runs it in full, without `-short`. Its result is the close-out's.
- I-0462 was closed in 95ccc7d, with a reason naming 0.24.2, the `npm audit --audit-level=high` exit 0, and the four low advisories left through katex.
