---
id: T-4253
type: task
nature: feature
title: The roles README, strategic-agents.md, and the settings index say when the story's agent starts and where auto_restarts comes from
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:33Z
updated: 2026-12-31T23:13:42Z
transitions: []
stream: S-1003
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/operators/settings.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, docs/users/flai.md, template/CHANGELOG.md]
after: [T-4252, T-4653]
---
# T-4253 The roles README, strategic-agents.md, and the settings index say when the story's agent starts and where auto_restarts comes from

## Work

Write `## When the story's agent starts` in the roles README and its template copy. Name the story role's triggers in `design/system/strategic-agents.md` § Role files, and the role's `auto_restarts` beside `agent.auto_restarts` in `docs/operators/settings.md`. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4252, whose behaviour the text describes.

## Done when

- The documents describe what T-4252 built, and the markdown lint, `flai check --strict`, and the settings index test pass.

## Notes

Added by planner-S-1003 on 2026-12-29:

- It waits for T-4653 too. The README should say that an agent whose trigger leaves out the thread or the message entry holds `wait_for_events` rather than ending.
- Two guides state the limit's order without the role, so the role's level makes them wrong: `docs/users/flai.md` ("Where it sets none, the host's … applies, and else 2", and the `--unset` line's "back to the host's, else 2") and `docs/operators/index.md` § Automatic restart ("2 when unset"). `design/system/project-manifest.md` states the order in its `agent` example, its list of levels, and its settings table.
- Say in the README which starts no trigger gates: the usage-limit retry and the operator's own start, restart, and Retry.
- Say how `flai upgrade` treats an edit of `trigger` and `auto_restarts`, as S-0997's ADR decides. Under the strategic roles' rule the next upgrade would replace it.

Added by planner-S-1003 on 2026-12-31:

- Say in `docs/operators/settings.md` that `story.md`'s `auto_restarts` counts over the host's only where it differs from the baseline's 2, so a project that wants exactly 2 over its host's value sets it in the manifest. TH-1535 confirmed this.
- `docs/operators/runbooks/migrate.md` states the order too: "a project's own value wins, then the host's, then 2". Add the role's level there.
- `design/system/flai-cli.md`, in its paragraph on `withActions` and `nextActs`, says the thread at the restart limit carries **Restart the agent** and **Allow n restarts**. With restarts left out of the trigger it carries the first alone, as T-4252 builds it. T-4653 changes the file first, in the layer before.
