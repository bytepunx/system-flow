# scripts/tools

The npm tools this repository's scripts install, one folder per tool. Each folder holds a `package.json` that names the tool at an exact version, the one home of that version, and a `package-lock.json` that pins the tool and every package under it by hash. The scripts install a tool only with `npm ci` from its folder, which refuses a package whose hash differs from the lockfile's, never with `npm install <package>` or `npx` (I-0394); `scripts/ci-pins.sh` fails a script that does.

| Folder | Tool | Installed by | Into |
|--------|------|--------------|------|
| `markdownlint/` | markdownlint-cli2 | `install-tools.sh`; `lint-md.sh` when the one on `PATH` is not the pinned version | `.flai-cache/markdownlint`, linked from `bin/`; `lint-md.sh`'s copy in the tool cache, `$TOOL_CACHE/markdownlint` |
| `pnpm/` | pnpm | `install-tools.sh` | `.flai-cache/pnpm`, which `env.sh` puts on `PATH` |

## Change a pin

1. Set the new exact version in the folder's `package.json`.
2. In the folder, run `npm install --package-lock-only`, which rewrites `package-lock.json` and installs nothing.
3. Run `npm audit --audit-level=high` in the folder: the `npm-audit` job of `.github/workflows/vulnerability-scan.yml` runs it on each folder's lockfile.
4. Commit `package.json` and `package-lock.json` together. The next `install-tools.sh` or `lint-md.sh` run installs the new version, since its installed lockfile no longer matches.

The versions are recorded in [design/tech/ci.md](../../design/tech/ci.md) and [design/tech/node.md](../../design/tech/node.md).
