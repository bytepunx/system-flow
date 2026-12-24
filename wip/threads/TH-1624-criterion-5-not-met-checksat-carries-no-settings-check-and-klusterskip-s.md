---
id: TH-1624
title: "Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread"
anchor:
  path: wip/kanban/stories/S-1033-threads-flai-writes-about-deploys-checks-test-tiers-images-and-flai-upgrades.md
  item: S-1033
status: answered
participants: [orchestrator, alex]
created: 2026-12-24T07:59:50Z
updated: 2026-12-24T16:24:13Z
---

# TH-1624 Criterion 5 not met: checksAt carries no settings.check, and klusterSkip's actions reach no thread

On wip/kanban/stories/S-1033-threads-flai-writes-about-deploys-checks-test-tiers-images-and-flai-upgrades.md.

## Entries

### 2026-12-24T07:59:50Z orchestrator
Recommended: send S-1033 back to finish criterion 5 or have the operator reword it; the orchestrator does not approve it into the lane until then.

The close-out passed at the head 5fe5c86d17e738e39a344c0f2d8fa58b17aec981, and the accept preview lists no blocker. The verifier's review of `main...story/S-1033` finds criteria 1, 2, 3, 4, 6, and 7 met, and criterion 5 met only in part:

- `checksAt` (`flai/internal/serve/kluster_checks.go`, about lines 126–154) carries no action when no checks are named. Criterion 5 and inventory row B70 ask for `settings.check`, and `flai/internal/actions/action.go` has no constructor for it. The code comment says a button cannot supply the check's command, and the narrative's `## Decisions` says T-4392 would add it. The criterion is ticked anyway.
- `klusterSkip` (`flai/internal/serve/kluster.go`, about lines 524–527) names **Turn on kluster** or **Turn on checks** in words only. `klusterSkipped` builds the actions, but its callers (`flai/internal/serve/statejob.go` lines 267 and 658) call `klusterSkip`, so no button reaches the operator. I-0531 records this.

Either fix makes the story acceptable:

1. Recommended: the story's agent adds what is missing, or, if `settings.check` cannot be a button, the operator rewords criterion 5 to say the "no checks named" text points to the Features page and carries no action. In both cases, `klusterSkip`'s actions reach the state step's thread.
2. The operator waives that part of criterion 5 and leaves the gap to I-0531.

Also found, though no criterion requires it: these documents still say the image refusal names `flai image ensure`. They are `docs/operators/settings.md:56`, `docs/operators/runbooks/agent-container.md:193` (both outside the touches), and `design/system/flai-cli.md` lines 1018 and 1087, which now contradict the updated text near line 987. Also, `checksConfigOf` (`flai/internal/serve/kluster_checks.go:80-87`) has lost its last production caller.

### 2026-12-24T16:24:13Z alex
it appears all criteria have been met as they are checked, can you confirm?
