---
id: D-0852
title: "Send S-1096 back: \"Take them to main\" can put a story's commits on main before the story is accepted: fix it"
kind: answer
sources: [TH-1821, S-1096]
topics: [dashboard, git, acceptance, cli]
paths: [flai/internal/hostapi/main_switch.go, flai/internal/hostapi/main_status.go]
date: 2026-12-31
status: absorbed
absorbed_by: "design/system/flai-cli.md#the-host-apis-methods"
asked_again: []
cited: []
---

# D-0852 Send S-1096 back: "Take them to main" can put a story's commits on main before the story is accepted: fix it

`main.switch` never takes to main a commit that a story's branch holds, whatever branch is checked out, since a story's commits reach main only by its acceptance.

S-1096 first checked only the name of the branch checked out. The orchestrator's review found two states that passed the check while they held a story's commits: no branch checked out at a story's commit, and another branch cut from a story's branch. It asked on TH-1821 whether to fix that first or to land the story and file an issue. The operator, alex, answered "fix it" at 2026-12-31T18:20:33Z, which sent the story back.

The fix refuses `take` as `story_branch`, and does not offer **Take them to main**, while a `story/S-nnnn` branch, on the host or as last fetched from a remote, holds any commit main lacks. `main.status` names that branch as `ahead_story`.

One effect, from the agent's reply: a story started or synced while the main checkout is off main can take in that branch's commits. `take` is then refused for those too, since git cannot tell them from the story's own. `leave` still puts the checkout back on main.

`design/system/flai-cli.md` states the rule in its entries for `main.status` and `main.switch`.

Sources: TH-1821, S-1096.
