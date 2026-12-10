---
id: T-3925
type: task
nature: remediation
title: markdownlint-cli2 is pinned at 0.24.2 in scripts/tools/markdownlint, and its lockfile audits clean at the high level
status: in-progress
parent: S-0926
owner: alex
created: 2026-12-10T02:36:10Z
updated: 2026-12-10T03:40:44Z
transitions:
  - to: ready
    at: 2026-12-10T03:39:59Z
    by: agent-S-0926
  - to: in-progress
    at: 2026-12-10T03:40:00Z
    by: agent-S-0926
stream: S-0926
tags: [markdownlint, dependencies, security]
touches: [scripts/tools/markdownlint/package.json, scripts/tools/markdownlint/package-lock.json, ".github/workflows/system-flow-check.yml"]
---
# T-3925 markdownlint-cli2 is pinned at 0.24.2 in scripts/tools/markdownlint, and its lockfile audits clean at the high level

## Work

`scripts/tools/markdownlint/package.json` pins `markdownlint-cli2` at 0.20.0. Its `package-lock.json` holds js-yaml 4.0.0 to 4.3.1 and markdown-it up to 14.3.2, two high advisories that the `npm-audit` job of `.github/workflows/vulnerability-scan.yml` fails on (I-0462). npm offers no fix but 0.24.2.

Change the pin as `scripts/tools/README.md` § Change a pin says:

1. Set `markdownlint-cli2` to `0.24.2` in `package.json`. Take a newer exact version only if 0.24.2's lockfile still fails the audit at the high level, and say why in the narrative's `## Decisions`.
2. In `scripts/tools/markdownlint/`, run `npm install --package-lock-only`, which rewrites `package-lock.json` and installs nothing.
3. Run `npm audit --audit-level=high` in the folder. This is the command the CI job runs, and it is the test that reproduces I-0462. Record its summary line in this task's `## Notes`, with any moderate advisory it still lists, such as katex through micromark-extension-math.
4. Run `scripts/lint-md.sh --bin`. It installs the new pin from the lockfile with `npm ci` into the tool cache and prints its path. Check that the path's `markdownlint-cli2 --version` reports 0.24.2.

Read which `markdownlint-cli2` the CI step `DavidAnson/markdownlint-cli2-action` v24.2.0 in `.github/workflows/system-flow-check.yml` bundles. Record in `## Notes` whether CI and the local pin now run the same version.

This task waits for no other task. It is the layer every other task builds on.

## Done when

- [ ] `scripts/tools/markdownlint/package.json` names `markdownlint-cli2` at an exact version, 0.24.2 unless a reason is recorded.
- [ ] `package-lock.json` was rewritten from it, and `npm audit --audit-level=high` in the folder exits 0. Its output is recorded in `## Notes`.
- [ ] `scripts/lint-md.sh --bin` prints a `markdownlint-cli2` that reports the new version.
- [ ] `## Notes` says which version the CI lint action runs.

## Notes
