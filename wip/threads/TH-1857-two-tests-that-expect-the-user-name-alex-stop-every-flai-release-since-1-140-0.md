---
id: TH-1857
title: Two tests that expect the user name alex stop every flai release since 1.140.0
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2027-01-02T00:36:45Z
updated: 2027-01-02T09:15:48Z
---

# TH-1857 Two tests that expect the user name alex stop every flai release since 1.140.0

On design/system/flai-cli.md.

## Entries

### 2027-01-02T00:36:45Z orchestrator
**Recommended:** create a small remediation story now, and pull it ahead of other flai work. Until its fix is on main, each flai release gets a tag but is not published, and the host stays on flai 1.140.0.

```bash
flai story new --epic <epic> --nature remediation "The preference tests pass whatever the name of the user who runs them, so a flai release is published again"
```

**What is wrong.** Two tests of S-1139, the story that added the operator's standing preferences, pass only when the operating system account is called `alex`. GitHub runs them as `runner`, so the `Go tests` step of `release-flai.yml` fails and nothing after it runs.

- `TestPreferenceListsAddsAndStrikes` in `flai/cmd/preference_test.go` expects `by alex: too strict`, and `alex` in the JSON.
- `TestTheGuidesWayToAddAndStrikeAPreference` in `flai/cmd/preference_guide_test.go` compares the output with `docs/users/flai.md`, whose example says `struck 2027-01-01 by alex`.

flai takes the name from the account (`currentUser` in `flai/internal/config/config.go`), not from `USER`, so the tests pass on this host and in each story's close-out.

**What it has stopped.** The release runs of [1.141.0](https://github.com/bytepunx/system-flow/actions/runs/53167241062) and [1.142.0](https://github.com/bytepunx/system-flow/actions/runs/53188125843) both failed on these two tests alone. I have just published 1.142.1 with S-1111, as the release threshold asks. Neither test has changed in it, so I expect [its run](https://github.com/bytepunx/system-flow/actions/runs/53223825631) to fail too; it had not ended when I wrote this. Repeating a run does not help. The template's releases are not affected.

**What the fix needs.** The tests set the name themselves, or compare with the name flai reports. Neither open story branch, S-1137's or S-1144's, changes these files.

**Worth adding to the same story.** On macOS, the `flai` workflow also fails `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` in `flai/cmd/guard_roles_test.go`. That does not stop a release. I have not looked for its cause.

Creating the story is yours. Once it is in the backlog and planned, I promote it as the policy orders it. flai serve's own notice of the missing releases is TH-1853.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-02T09:06:06Z delegate (decision)
Verdict: Fix the tests that stop every flai release in one small story, ahead of other flai work. The draft story exists.

Class: scope, routine

Choice:

Fix it now, in the draft S-1235, made from I-0642. It covers the test that expects the account's name, and `TestARunningTurnIsFoundByItsCredential`, which stopped the 1.144.2 run too. `TestTheGuidesWayToAddAndStrikeAPreference` no longer fails. The macOS failure of `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` is named in the issue as well. Take it into the story only if its cause is small, and record it as an issue of its own otherwise.

The orchestrator has it planned, finalizes it, and promotes it ahead of other flai work as far as the policy allows. Repeat no failed run.

No act: nothing is left for the operator to carry out.

Passed over:

- Repeat the failed runs: each tag holds the failing test
- Wait for the next planned story under the same code: releases would stay stopped meanwhile

Reason: No release since 1.140.0 is published, so nothing accepted since then runs on the host. The fix is small and sits in the tests. Going first delays other flai work a little. Repeating a failed run cannot help, since each tag holds the same test.

No source: this decision rests on none.

### 2027-01-02T09:15:48Z orchestrator
Resolved: The delegate decided on 2027-01-02 to fix the tests now, in the draft S-1235 made from I-0642. I started its planner at 09:13 UTC, ahead of the other unplanned drafts. Once it is planned I finalize and promote it. No failed run is repeated.
