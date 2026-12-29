---
id: D-0742
title: A flaiover lockfile update for pnpm audit advisories moves only the packages they name, through overrides that are then removed, never a whole pnpm update, which also moves prettier-plugin-svelte and restyles 83 files
kind: decision
sources: [S-0925, I-0461, S-1077]
topics: [flaiover, code, dependencies]
paths: [flaiover/pnpm-lock.yaml, flaiover/package.json, flaiover/pnpm-workspace.yaml, design/tech/node.md]
date: 2026-12-10
status: absorbed
absorbed_by: "design/tech/node.md#nodejs-and-pnpm"
asked_again: []
cited: [T-4617]
---

# D-0742 A flaiover lockfile update for pnpm audit advisories moves only the packages they name, through overrides that are then removed, never a whole pnpm update, which also moves prettier-plugin-svelte and restyles 83 files

S-0925 cleared the advisories `pnpm audit --audit-level=high` failed on in `flaiover/pnpm-lock.yaml` (I-0461). Its plan was to raise the floors and run `pnpm update`. Its agent did otherwise. From S-0925's Decisions (`wip/archive/agents/S-0925.md`):

```text
The lockfile moves only the packages the advisories name and what they pull in, not a whole `pnpm update` as T-3927 planned: that also moved prettier-plugin-svelte to 4.2, whose style 83 Svelte files fail, which has nothing to do with the advisories.
```

`flaiover/package.json` allows that move, since it gives `prettier-plugin-svelte` as `^4.1.0`, so any whole update meets it. Moving to 4.2 is a restyle of its own.

How it was done, from S-0925's `### Results`: raise the floor of a direct dependency in `package.json`, and move a transitive one with an entry under `overrides` in `flaiover/pnpm-workspace.yaml`, removed again once the lockfile holds the new version. Run it with `scripts/flaiover-pnpm.sh`. A lockfile change selects no vitest tier, so run `flai test flaiover` by name, and `scripts/flaiover-build.sh`.

S-1077 did the same for `parse5` and `es-toolkit`. From its Decisions (`wip/archive/agents/S-1077.md`):

> parse5 moved by upgrading jsdom 30.1.0 to 31.3.0 (^31.3.0, the newest), which asks for parse5 ^8.1.1: the lockfile holds parse5 8.1.1 alone. No override.
>
> es-toolkit moved inside mermaid 12.4.1's own range (^1.45.1): a temporary overrides entry ^1.53.1 in flaiover/pnpm-workspace.yaml resolved 1.54.0, the entry was removed, and the lockfile kept 1.54.0 with --frozen-lockfile passing.

It wrote the rule into [node.md](../tech/node.md), in the row Transitive advisories.

Sources: S-0925, I-0461, S-1077.
