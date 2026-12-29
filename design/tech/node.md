---
title: Node.js and pnpm
updated: 2026-12-29
status: active
topics: [sveltekit]
---

# Node.js and pnpm

| | |
|-|-|
| Node version | 24 LTS, pinned in `flaiover/.nvmrc` and `engines`, and the Dockerfile base image `node:24.22.2-alpine3.24`, by digest ([docker.md](docker.md)); the dev host runs 25 and has no corepack, so `scripts/install-tools.sh` installs pnpm into `.flai-cache/pnpm`, and all Node caches live under `.flai-cache`. The same script installs markdownlint-cli2 into `.flai-cache/markdownlint` and links it from `bin/`, where `scripts/lint-md.sh` runs it ([ci.md](ci.md)). Both install with `npm ci` from a committed lockfile, below |
| pnpm version | 10, pinned via `packageManager` in `flaiover/package.json` and enabled by corepack |
| pnpm store | `.flai-cache/pnpm-store` of the main checkout, shared by every worktree, set by `scripts/env.sh` as `npm_config_store_dir`. Add a dependency with `scripts/flaiover-pnpm.sh add <package>`, not a bare `pnpm add`, which uses the default store and may be another pnpm on the host's `PATH`; `scripts/flaiover-install.sh` purges an install from another store and makes it again from this one (I-0177) |
| Native bindings | Both libcs': `flaiover/pnpm-workspace.yaml` sets `supportedArchitectures` with `libc: [glibc, musl]`, so one `node_modules` holds `@rolldown/binding-linux-x64-gnu` and `-musl` and the like, and serves the host and the Alpine agent container that share a story's worktree. The lockfile records both variants already. `scripts/flaiover-install.sh --if-needed` installs again when `pnpm-lock.yaml`, `package.json`, `pnpm-workspace.yaml`, or `.npmrc` is newer than the last install, so a change to the install configuration reaches an install already made (I-0259, S-0706) |
| Tool lockfiles | `scripts/tools/markdownlint/` and `scripts/tools/pnpm/` each hold a `package.json` naming its tool at one exact version, the version's one home, and a `package-lock.json` that pins it and every package under it by hash. `scripts/install-tools.sh` installs each with `npm ci` from that lockfile, which refuses a package whose hash differs from it, and `scripts/lint-md.sh`, when no installed copy is the pinned one, as in CI and on a fresh clone, installs markdownlint-cli2 the same way into env.sh's tool cache, in place of `npx` (S-0905, I-0394). Dependabot proposes their updates weekly |
| Transitive advisories | An advisory `pnpm audit` reports in a package `flaiover/package.json` does not name is cleared by raising the package that brings it, when a release of that package asks for the patched version, else by moving it inside the range that package asks for: an `overrides` entry in `flaiover/pnpm-workspace.yaml` takes it to the patched version, then the entry is removed and the lockfile keeps the version. An override stays only when the lockfile falls back without it, with a comment naming its advisory and when it can go. Run each move through `scripts/flaiover-pnpm.sh` and move only the packages the advisory names, never a whole `pnpm update` (S-0925, S-1077). No override is kept: S-1077 cleared parse5 by raising jsdom to 31 and es-toolkit inside mermaid 12.4's range |
| Used in | `flaiover`; markdownlint-cli2 in `scripts/lint-md.sh` |

## Why

- Node 24 is the active LTS line through 2027. Host machines may run newer (the dev host has 25) but builds and the image use the LTS to keep the container boring.
- pnpm for a strict `node_modules`, fast installs, and one lockfile the Docker build can cache. The Docker build and CI install flaiover from `flaiover/pnpm-lock.yaml` alone, with `--frozen-lockfile` (`flaiover/Dockerfile`, `.github/workflows/flaiover.yml`). It is flaiover's one lockfile: S-0630 removed the `package-lock.json` files at the root and in `flaiover/`, which nothing read (I-0297), and `scripts/ci-pins.sh` fails a second one there or one at the root. The caret ranges in `flaiover/package.json` stay: the frozen lockfile is the pin.
- The two tools the scripts install from npm have lockfiles of their own under `scripts/tools/`, since neither is a flaiover dependency. A plain `npm install <tool>@<version>` or `npx --yes <tool>@<version>` checks nothing npm fetches against a recorded hash, while `scripts/install-tools.sh` pins ShellCheck by SHA-256; `npm ci` from a committed lockfile gives the npm tools the same check (I-0394). Their `package.json` files name exact versions, with no caret, so the lockfile and the version agree.
