---
id: S-1135
type: story
nature: feature
title: Each class of decision the delegate makes is a setting of its own, on by default, that the operator turns off on its settings page
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:48Z
updated: 2027-01-01T10:25:09Z
transitions:
  - to: ready
    at: 2027-01-01T02:59:00Z
    by: alex
  - to: in-progress
    at: 2027-01-01T08:32:52Z
    by: agent-S-1135
  - to: review
    at: 2027-01-01T10:10:48Z
    by: agent-S-1135
  - to: validate
    at: 2027-01-01T10:18:02Z
    by: flai
  - to: done
    at: 2027-01-01T10:25:09Z
    by: orchestrator
blocked:
  - from: 2027-01-01T08:32:53Z
    until: 2027-01-01T09:08:05Z
    reason: awaiting the operator on TH-1835
  - from: 2027-01-01T09:09:55Z
    until: 2027-01-01T09:10:25Z
    reason: awaiting the operator on TH-1835
tags: [cli, dashboard]
topics: [orchestration, permissions]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/cmd/manifest.go, flaiover/src/lib/components/StrategicSettings.svelte, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, flai/internal/manifest/settings_test.go, flai/internal/check/roles_test.go, flai/cmd/manifest_test.go, docs/users/flai-reference.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/guard/classes.go, flai/internal/guard/classes_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/claudecode.go, flai/internal/guard/claudecode_test.go, flai/internal/guard/opencode.go, flai/internal/guard/opencode_test.go, flai/cmd/guard.go, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", flai/internal/hostapi/settings_roles_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, design/issues/I-0631-the-mcp-test-tool-fails-the-delegate-s-guard-test-since-the-tests-inherit.md, design/issues/summary.md, flai/cmd/settings_doc_test.go, flai/internal/check/check_layout.go, flai/internal/manifest/delegate_classes_test.go, flai/cmd/role_test.go, design/components/flaiover/src/lib/components/StrategicSettings.examples.json, flai/internal/hostapi/settings_test.go, flai/cmd/guard_classes_test.go, design/system/agent-adapters.md]
after: [S-1134]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 5903
  priced_by: harness
  turns:
    - day: 2027-01-01
      ceremony: 1
      test_runs: 1
      work: 67
  subagents:
    - type: general-purpose
      runs: 3
      calls: 34
      cost: 5.4749
      last: 2027-01-01T08:50:54Z
    - type: verifier
      runs: 6
      calls: 49
      cost: 2.5436
      last: 2027-01-01T10:05:33Z
  models:
    - model: claude-opus-5-6
      input: 26527
      output: 229731
      cache_read: 18093061
      cache_write: 1799754
      cost: 19.8981
    - model: claude-sonnet-5-6
      input: 114
      output: 71820
      cache_read: 4130520
      cache_write: 564864
      cost: 2.5436
  strategic:
    - kind: planner
      seconds: 272
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 30998
          cache_read: 4463079
          cache_write: 305560
          cost: 3.9572
    - kind: orchestrator
      seconds: 511
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 43
          output: 365
          cache_read: 1753114
          cache_write: 295019
          cost: 2.6212
        - model: claude-sonnet-5-6
          input: 40
          output: 209
          cache_read: 2750680
          cache_write: 216142
          cost: 1.5604
cost_of_delay:
  value: 202.85
  by: planner-S-1135
  at: 2027-01-01T01:55:30Z
forecast:
  duration: 1h35m
  delivery: 2027-01-01T10:19:00Z
  basis: "Its own forecast of 1h35m; 2nd in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2027-01-01T08:32:30Z
finalized:
  by: orchestrator
  at: 2027-01-01T01:58:42Z
evidence:
  - criterion: "The nine classes of the ADR's section 4 are settings `roles.delegate.permissions.<class>`, and `flai manifest set` reads and writes each"
    commit: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
    files: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/cmd/manifest.go]
    test: TestEditSettingsWritesEachClass, TestEachClassIsListedWithWhatItCovers, TestManifestSetWritesTheDelegatesClasses
    by: agent-S-1135
    at: 2027-01-01T10:10:38Z
  - criterion: "An absent class reads as on for the delegate alone; an absent permission of any other role still reads as off, and a role file that tries to set a default is refused"
    commit: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
    files: [flai/internal/manifest/manifest_roles.go, flai/internal/roles/roles.go]
    test: TestDelegateDecidesEachClassUnlessItIsOff, TestAnAbsentPermissionOfAnyOtherRoleIsOff, TestARoleFileSetsNoDefault
    by: agent-S-1135
    at: 2027-01-01T10:10:38Z
  - criterion: "Only the operator can change one: the guard refuses every session `flai serve` started, the delegate included"
    commit: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
    files: [flai/internal/guard/classes.go, flai/internal/guard/claudecode.go, flai/internal/guard/opencode.go, flai/cmd/guard.go]
    test: TestTheDelegatesClassesAreTheOperatorsToChange, TestAClassesKeyIsFoundHoweverTheLineGivesIt, TestAnEditOfTheManifestIsJudgedByTheClassesItLeaves, TestGuardKeepsTheDelegatesClassesTheOperators
    by: agent-S-1135
    at: 2027-01-01T10:10:38Z
  - criterion: The delegate's settings page shows each class with what it covers in words and a switch, and says when the host action is off
    commit: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
    files: [flaiover/src/lib/components/StrategicSettings.svelte, "flaiover/src/routes/workflow/[role]/+page.svelte"]
    test: "StrategicSettings.svelte.test.ts, the delegate's classes of decision; RolePage.svelte.test.ts, the Settings tab says its host action is off"
    by: agent-S-1135
    at: 2027-01-01T10:10:38Z
  - criterion: "A class that is not in the list, or a value that is neither `true` nor `false`, is refused with the classes to choose from"
    commit: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
    files: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go]
    test: TestEditSettingsRefusesAClassThatIsNone, TestManifestSetWritesTheDelegatesClasses, TestTheDelegatesClassesAreCheckedOnTheirLines
    by: agent-S-1135
    at: 2027-01-01T10:10:38Z
---
# S-1135 Each class of decision the delegate makes is a setting of its own, on by default, that the operator turns off on its settings page

## Goal

Give the operator one switch for each kind of decision the delegate makes, so that they can keep the kinds they care about.

The operator departs from a recommendation by subject: never on routine steps, often on design. Every class starts on, and a class turned off leaves its threads with the operator.

## Acceptance criteria

- [x] The nine classes of the ADR's section 4 are settings `roles.delegate.permissions.<class>`, and `flai manifest set` reads and writes each
- [x] An absent class reads as on for the delegate alone; an absent permission of any other role still reads as off, and a role file that tries to set a default is refused
- [x] Only the operator can change one: the guard refuses every session `flai serve` started, the delegate included
- [x] The delegate's settings page shows each class with what it covers in words and a switch, and says when the host action is off
- [x] A class that is not in the list, or a value that is neither `true` nor `false`, is refused with the classes to choose from

## Tasks
- T-4879 The manifest holds the nine classes as roles.delegate.permissions.<class>, each on when absent for the delegate alone, and flai manifest set reads and writes them
- T-4880 The delegate's role file names its classes, and a role file that sets a default or grants a call under a class is refused
- T-4881 flai guard refuses every session flai serve started a change of the delegate's classes, by command, by the host API, and by an edit of system-flow.yaml
- T-4882 The delegate's settings page shows each class with what it covers and a switch, and says when the host action is off
- T-4883 The design, the guides, and the template's changelog say what each class covers, how the operator turns one off, and who may not

## Notes

ADR-0433, section 4, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1135.

- **After.** S-1134 alone: this story changes files that one writes, the delegate's role file and the list of the delegate's settings with `roles.delegate.after` and `roles.delegate.schedule` in it, and adds to the page it makes. ADR-0433 comes from S-1113, which S-1134 waits for.
- **Touches, all files and no folder.**
  - Declared: the first 13, kept. `flai/internal/guard/roles.go`, `flaiover/src/lib/roles.ts`, and `RolePage.svelte` may turn out to need no change; T-4881 and T-4882 say to drop them then.
  - Layout, from the commits that gave the assistant its permissions (S-0970, S-0974, S-0976): the manifest's tests, the check's test of the roles' settings, the command's test, and the test of what `settings.get` lists for a role.
  - Layout, found by reading the code: `flai/internal/roles/roles.go` and its tests, which judge a role file's `permissions`; the guard's `call.go`, `claudecode.go`, and `opencode.go` with their tests, since the guard keeps no old and new text of an edit today; `flai/internal/guard/classes.go` and its test, new; and the role page's route with a test of its own, new.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md` (46%), `design/system/flai-cli.md` (40%), `docs/users/flai-reference.md` (39%), `docs/operators/index.md` (20%), `template/CHANGELOG.md` (14%), `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md` (11%), and the manifest's and the guard's files (4% to 10%).
  - Left out of it: `design/system/workflow.md` and the convention `strategic-agents.md`, which say nothing this story changes; `design/adrs/README.md`, since ADR-0433 is written; `manifest.go`, since the roles' settings are in `manifest_roles.go`; and `serve_actions.go`, `writes_test.go`, and the MCP server, since this story adds no host action, no host API method, and no MCP tool.
- **Forecast, 1h35m.** As `flai forecast` gives it for 43 touches. It stands: S-0970, which gave the assistant its first permissions in the same four places, took 1h20m, and the four stories that widened them took 33m, 58m, 1h4m, and 1h53m. This one also has the guard read what an edit changes, which is new.
- **Delivery, 2027-01-03T01:25Z.** As `flai forecast` gives it, 31st in the pull order, behind S-1134. flai plays it out again after each acceptance.
- **Cost of delay, 202.85 USD a week.** As `flai cod` works it out: this story's 1h35m of the 9h22m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It rose from 86.57 with the longer forecast, and it moves again when the other stories are planned.
- **What no task covers.** The guard reads a command line and not what a program writes, so a script run by a story's agent could still change a class in `system-flow.yaml` on its branch. TH-1829 keeps the delegate's settings with the operator, so the acceptance of such a branch belongs with them too. S-1137 writes that rule for the files that define the delegate, and the plan's thread proposes that it name these keys.
- 2027-01-01T10:18:02Z: moved to validate: approved by orchestrator at 2027-01-01T10:17:09Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
- Lane: S-1135-20270101T101804Z
- Enqueued verified: e4ea9baa829e1bc1dc6d1ef40220092d95adeee7
- At: 2027-01-01T10:25:09Z

Verdict: all five criteria are met at e4ea9baa829e1bc1dc6d1ef40220092d95adeee7, with tests for their success and failure paths; the close-out passed at that commit, and no changed file is outside the story's touches.

- 1: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/cmd/manifest.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest_test.go
- 2: flai/internal/manifest/manifest_roles.go, flai/internal/roles/roles.go, flai/internal/manifest/delegate_classes_test.go, flai/internal/roles/roles_test.go
- 3: flai/internal/guard/classes.go, flai/internal/guard/call.go, flai/internal/guard/claudecode.go, flai/internal/guard/opencode.go, flai/internal/guard/guard.go, flai/cmd/guard.go, flai/internal/guard/classes_test.go, flai/cmd/guard_classes_test.go
- 4: flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/routes/workflow/[role]/+page.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts
- 5: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/manifest_test.go
