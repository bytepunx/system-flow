---
id: T-3966
type: task
nature: remediation
title: Say in kluster.md and the user guide that flai kluster env and exec take the cluster of the block at the namespace record's commit
status: done
parent: S-0934
owner: alex
created: 2026-12-11T05:06:23Z
updated: 2026-12-11T06:42:25Z
transitions:
  - to: ready
    at: 2026-12-11T06:41:54Z
    by: agent-S-0934
  - to: in-progress
    at: 2026-12-11T06:41:54Z
    by: agent-S-0934
  - to: done
    at: 2026-12-11T06:42:25Z
    by: agent-S-0934
stream: S-0934
tags: [docs, kluster]
touches: [design/system/kluster.md, docs/users/flai.md, design/system/flai-cli.md]
after: [T-3965]
usage:
  source: log
  seconds: 31
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 214
      output: 3889
      cache_read: 720444
      cache_write: 45098
      cost: 0.5835
---
# T-3966 Say in kluster.md and the user guide that flai kluster env and exec take the cluster of the block at the namespace record's commit

## Work

Describe the behaviour T-3965 built, in the present tense, in the documents that describe `env` and `exec`.

- `design/system/kluster.md`:
  - In the bullet on the agent's variables (the one that names `Cluster.AgentEnv` and `flai kluster exec`), say the variables come from the cluster of the `kluster:` block and config file at the record's commit, as a checks run's do (ADR-0353). Say a block unreadable there refuses, naming the commit.
  - In the "Where it holds" bullet, correct the sentence that says `KlusterEnv` gives `flai kluster env` and `exec` their variables. `KlusterEnv` gives them to `flai checks`, and `env` and `exec` read the record at any commit through the agent's call.
  - In the Commands table rows for `flai kluster exec` and `flai kluster env`, add the cluster at the record's commit and the new refusal to the exit codes.
- `docs/users/flai.md`, under "A story's agent works in its namespace": in the `env` and `exec` bullets, say the variables name the cluster the namespace was deployed to from the branch's block.
- Leave `docs/operators/settings.md` alone unless its `FLAI_KLUSTER_*` row is now wrong. If you change it, add it to this task's touches first: it runs the `settings-index` tier.

It waits for T-3965, whose behaviour and refusal text it describes.

## Done when

- Both documents say `flai kluster env` and `exec` give the cluster of the block at the namespace record's commit, and how they refuse an unreadable block.
- No line still says `KlusterEnv` gives `env` and `exec` their variables.
- The markdown lint and `flai check --strict` pass on the changed files.

## Notes
