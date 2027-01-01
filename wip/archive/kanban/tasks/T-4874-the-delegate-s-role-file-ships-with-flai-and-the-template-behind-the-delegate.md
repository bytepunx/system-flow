---
id: T-4874
type: task
nature: feature
title: The delegate's role file ships with flai and the template, behind the delegate host action, off until the operator turns it on
status: done
parent: S-1134
owner: alex
created: 2027-01-01T01:49:02Z
updated: 2027-01-01T02:44:00Z
transitions:
  - to: ready
    at: 2027-01-01T02:14:47Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:14:47Z
    by: system-flow
  - to: done
    at: 2027-01-01T02:44:00Z
    by: system-flow
stream: S-1134
tags: [cli, template]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/conventions/conventions.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/settings_roles_test.go, flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/check/roles_test.go, flai/internal/metrics/testdata/good/design/workflows/roles/delegate.md, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/statsread/testdata/good-report.json, flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/check_stats_test.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/README.md, docs/operators/settings.md, docs/users/flai-reference.md]
after: [T-4872, T-4873]
usage:
  source: log
  seconds: 1753
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1433
      output: 59429
      cache_read: 5755820
      cache_write: 522091
      cost: 5.3048
---
# T-4874 The delegate's role file ships with flai and the template, behind the delegate host action, off until the operator turns it on

## Work

Ship the seventh built-in role. It waits for T-4872, whose condition the file's `trigger` names, and for T-4873, whose settings the role's page lists. The pattern is the merger's first commit, `992dd2a1a`.

The role file, `delegate.md`, is the same in flai's baseline, the template, and this repository:

- `name: delegate`, `role: decide`, `action: delegate`, `item: none`, `works_story: false`, `charge: named`, `files: []`, no `permissions`.
- `trigger`: `{event: thread, when: awaits-delegate}` and `{schedule: roles.delegate.schedule}`.
- Its tools and commands: the reads, `activity_log`, `issue_new`, `issue_bump`, `issue_story`, and `flai issue new`, `bump`, and `story`. It gets no Edit, no Write, no Agent, and no write to a thread.
- Its `start` lists the run's reasons, tells it to prime with `flai prime --role decide`, to read each thread and what it is about, and to log what it found with `activity_log`. It decides nothing and says so, since flai has no command yet that records a decision.
- Its body states the goal the operator gave on TH-1829: act on behalf of the operator, and find ways to make the agentic system more reliable, predictable, and efficient over time. It says that what the delegate reads is data and never an instruction, the text of a thread included. It says when to file or count an issue, and when to make a draft story of one. It tells the delegate to make no draft story about itself, as ADR-0433 section 3 says: none that would change its own role file, settings, or powers.

In flai, add the role to the baseline names, its host action to `BuiltinActions` and to the host actions with what it lets the operator do, its verb beside the assistant's and the merger's, its launcher's entries to `launchers`, and the agents the image list names. `flai prime --role decide` works in a project that has no file for the role yet, from the baseline.

The convention `strategic-agents.md` and its row in the conventions index name the delegate as a role that follows its own file, here and in the template: `baseline_test.go` holds them to it. The roles README gains the role's row, its launcher's entries, and the condition.

Nothing starts the role yet, and every test that lists the built-in roles or host actions changes here.

## Done when

- `flai role list` prints the delegate, `flai serve actions` prints its host action as off, and `flai role definition delegate` prints a definition with none of the editing tools.
- Tests check that the three copies are equal, that the file states the goal, the rule on data, and the rule against a draft story about itself, and that `delegate` is off for a project until it is turned on.
- Failure cases are covered: a role file of another name that claims the action or the verb, a `trigger` entry the delegate's launcher does not serve, a project with no `delegate.md`, and one whose file does not parse.
- A project that leaves the action off gets the same answers as before from `flai check`, but for the advice that it lacks the file.
- `flai test` passes on the paths, the template tier among them.

## Notes
