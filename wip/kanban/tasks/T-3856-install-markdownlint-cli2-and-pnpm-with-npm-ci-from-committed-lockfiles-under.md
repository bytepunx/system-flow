---
id: T-3856
type: task
nature: improvement
title: Install markdownlint-cli2 and pnpm with npm ci from committed lockfiles under scripts/tools
status: done
parent: S-0905
owner: alex
created: 2026-12-09T05:06:46Z
updated: 2026-12-09T20:46:59Z
transitions:
  - to: ready
    at: 2026-12-09T20:41:23Z
    by: agent-S-0905
  - to: in-progress
    at: 2026-12-09T20:41:39Z
    by: agent-S-0905
  - to: done
    at: 2026-12-09T20:46:59Z
    by: agent-S-0905
stream: S-0905
tags: [ci, supply-chain]
touches: [scripts/tools/markdownlint/package.json, scripts/tools/markdownlint/package-lock.json, scripts/tools/pnpm/package.json, scripts/tools/pnpm/package-lock.json, scripts/install-tools.sh, scripts/lint-md.sh, ".github/dependabot.yml", design/tech/node.md]
usage:
  source: log
  seconds: 320
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 46
      output: 20667
      cache_read: 2633372
      cache_write: 104261
      cost: 1.6225
---
# T-3856 Install markdownlint-cli2 and pnpm with npm ci from committed lockfiles under scripts/tools

## Work

`scripts/install-tools.sh` runs `npm install markdownlint-cli2@$MDLINT_VERSION` and `npm install pnpm@$PNPM_VERSION` with no lockfile, so nothing checks what npm fetches, while the same script pins ShellCheck by SHA-256 (I-0394). `scripts/lint-md.sh` falls back to `npx --yes markdownlint-cli2@<version>` in CI and on a fresh clone, the same hole.

- Commit a `package.json` and a `package-lock.json` for each tool, `scripts/tools/markdownlint/` naming markdownlint-cli2 at `lint-md.sh`'s `MDLINT_VERSION` and `scripts/tools/pnpm/` naming pnpm at `PNPM_VERSION`, each exact and `private: true`, the lockfile made with `npm install --package-lock-only` so every package carries its `integrity`.
- In `install-tools.sh`, copy each pair into its prefix, `.flai-cache/markdownlint` and `.flai-cache/pnpm`, and run `npm ci --prefix <prefix> --no-audit --no-fund`, which refuses a package whose hash differs from the lockfile's. Keep the prefixes and the `bin/markdownlint-cli2` link, so `scripts/env.sh` and `lint-md.sh`'s version check stay as they are. Read each version from its `package.json`, so the pin has one home per tool, and drop the `PNPM_VERSION` and `MDLINT_VERSION` overrides there or make them fail when they differ.
- In `lint-md.sh`, replace the `npx --yes` fallback with the same `npm ci` into `.flai-cache/markdownlint`, then run it from there. Keep `MDLINT_VERSION` equal to the lockfile's version.
- Add an `npm` entry to `.github/dependabot.yml` for each of the two folders.
- Rewrite `design/tech/node.md`'s rows that say `flaiover/pnpm-lock.yaml` is the one lockfile and how `install-tools.sh` installs the two tools.

Waits for nothing: it is in the first layer.

## Done when

- `scripts/install-tools.sh` installs markdownlint-cli2 and pnpm only through `npm ci` from the committed lockfiles, and a lockfile whose `integrity` is altered makes it fail.
- `scripts/lint-md.sh` runs no `npx` of a named package and lints the repository clean on a clone with no `.flai-cache/markdownlint`.
- `.github/dependabot.yml` watches both folders, `design/tech/node.md` says what the scripts now do, and `scripts/shellcheck.sh` passes on the two scripts.

## Notes
