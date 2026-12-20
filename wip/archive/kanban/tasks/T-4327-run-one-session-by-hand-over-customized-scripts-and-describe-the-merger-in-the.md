---
id: T-4327
type: task
nature: feature
title: Run one session by hand over customized scripts, and describe the merger in the designs and guides
status: done
parent: S-1018
owner: alex
created: 2026-12-19T19:43:17Z
updated: 2026-12-20T02:22:42Z
transitions:
  - to: ready
    at: 2026-12-20T02:15:44Z
    by: agent-S-1018
  - to: in-progress
    at: 2026-12-20T02:15:44Z
    by: agent-S-1018
  - to: done
    at: 2026-12-20T02:22:42Z
    by: agent-S-1018
stream: S-1018
tags: [cli, template, agents]
touches: [design/system/strategic-agents.md, docs/operators/index.md, docs/users/flai.md, design/system/flai-cli.md, design/system/template.md, docs/operators/settings.md]
after: [T-4325, T-4326]
usage:
  source: log
  seconds: 418
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 755
      output: 35617
      cache_read: 8553588
      cache_write: 269181
      cost: 4.0037
---
# T-4327 Run one session by hand over customized scripts, and describe the merger in the designs and guides

## Work

Run one session by hand on a scratch project made from an older template whose build and test scripts the project customized, with the merger started, and record in the narrative which customizations it carried over and which blocks it left. Add a section, `The merger`, to `design/system/strategic-agents.md`; say in `docs/operators/index.md` what turning on its host action lets it do, beside the other roles; describe `flai upgrade resolve` and the merger's notes in `docs/users/flai.md` in a subsection of its own; and give `resolve` its own row or sentence in `design/system/flai-cli.md`. It waits for T-4325 and T-4326: the run needs the guard and the launcher, and the documents describe them as built.

## Done when

The narrative records the run's result, and the four documents describe the merger and `flai upgrade resolve` as built.

## Notes
