---
id: T-4917
type: task
nature: feature
title: "flai preference lists, adds, and strikes an entry: the operator's are stated, the delegate's always inferred, and nobody else writes one"
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:26:29Z
updated: 2027-01-01T14:06:32Z
transitions:
  - to: ready
    at: 2027-01-01T14:02:37Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T14:02:37Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:06:32Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [flai/cmd/preference.go, flai/cmd/preference_test.go, flai/cmd/root.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/preferences/preferences.go]
after: [T-4914, T-4915]
usage:
  source: log
  seconds: 235
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 444
      output: 10880
      cache_read: 1558968
      cache_write: 59472
      cost: 1.0069
---
# T-4917 flai preference lists, adds, and strikes an entry: the operator's are stated, the delegate's always inferred, and nobody else writes one

## Work

Give the record its command over the package of T-4912. It waits for T-4915, which says whether the operator answered after a decision of the delegate's and regenerates the same command reference, and for T-4914, whose rule judges what is written.

| Command | Who | What it does |
|---------|-----|--------------|
| `flai preference list`, with `--all` and `--json` | Anyone | Prints the entries that apply, and with `--all` the struck ones too |
| `flai preference add "<rule>" --applies "<when>" --thread TH-nnnn`, the thread more than once | The operator, and the delegate | Adds an entry and prints its number |
| `flai preference strike P-nn`, with `--reason` | The operator alone | Strikes an entry |

**Who wrote it is never an option.** It takes no `--by` and no `--kind`. The caller is judged as `flai thread decide` and `flai criteria waive` judge theirs:

- In a session `flai serve` started as the delegate, an added entry is `inferred`.
- In any other session `flai serve` started, the assistant's and a sub-agent's among them, adding and striking are refused. The refusal says to ask the operator on a thread, and gives the command they can run.
- Everywhere else the caller is the operator. Their entry is `stated`, and the strike carries their name.

**What the delegate may add.** ADR-0433 section 9 has it infer a rule from an overrule and from no other answer. So its entry is refused unless each thread it names holds a decision of its own that the operator answered afterwards. It is refused as well where an entry already names one of these threads, struck or not, so that one answer gives one rule and a struck rule does not come back.

Each thread named must exist, for the operator too. The command writes in the main checkout wherever it is run, and commits the record alone, unless `--no-commit` is given or the project sets `dashboard.autocommit: false`. Nothing else commits that file, and an uncommitted one would hold up a template upgrade. When the commit fails, the entry stands and the output says so.

Regenerate the command reference and the index of flags in the same commit.

## Done when

- Tests add as the operator and as the delegate, and find `stated` and `inferred`. They list with and without `--all`, as text and as JSON, and strike as the operator.
- Tests refuse an add and a strike to a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the assistant, and a role a project defines, and a strike to the delegate. They refuse a session with the delegate's role and no mark of `flai serve`. Nothing is written for any.
- Tests refuse the delegate a thread it did not decide, one the operator did not answer since, and one an entry names already, a struck one included.
- Failure cases are covered: no rule, no `--applies`, no thread, a thread that does not exist, a number that is unknown or struck already, a secret in each text, a record with a problem, a commit that fails, and a folder that is no git repository.
- A test commits with another file changed in the checkout, and finds the record alone in the commit.
- Adding in a project without the record makes it, and `flai check` passes on it.
- `flai test` passes on the paths, the settings index among them.

## Notes
