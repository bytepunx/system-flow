---
id: T-4918
type: task
nature: feature
title: The role files tell the delegate how to use the preferences and which one wins, and the curator to leave the record alone, which flai digest absorb holds it to
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:26:47Z
updated: 2027-01-01T14:13:04Z
transitions:
  - to: ready
    at: 2027-01-01T14:06:52Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T14:06:52Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:13:04Z
    by: agent-S-1139
stream: S-1139
tags: [cli, template]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline/curator.md, template/root/design/workflows/roles/curator.md, design/workflows/roles/curator.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/digest/decay.go, flai/internal/digest/decay_test.go, flai/cmd/role_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go]
after: [T-4916, T-4917]
usage:
  source: log
  seconds: 372
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 562
      output: 13759
      cache_read: 1971525
      cache_write: 75211
      cost: 1.2733
---
# T-4918 The role files tell the delegate how to use the preferences and which one wins, and the curator to leave the record alone, which flai digest absorb holds it to

## Work

Change what the two roles are told, in the three copies of each file: flai's baseline, the template's, and this repository's. It waits for T-4917, since a role file may name only a command that exists, and for T-4916, since the delegate is told that its pack holds the entries.

**The delegate.** Its file gains `flai preference add` among its commands, and not the strike. Its body gains a section on the preferences, as ADR-0433 section 9 has it:

- Its pack holds the operator's standing preferences. Read each before the first decision, and weigh every one whose `Applies` fits the thread.
- **Which one wins**, when two disagree: a stated one over an inferred one, then the narrower, then the newer, which is the one with the higher number. Give an example: at review, `P-05` is narrower than `P-02`.
- **Cite the one a decision rests on** by its number, as its source. Where a recommendation goes against a preference, overrule it.
- **On a design choice that none covers, decide all the same.** Take the option that is easiest to reverse among those that meet the criteria, and the recommendation when they are equal. Write in the reason the words "no preference covers this", since the operator reads those lines first.
- **Write an entry from one thing alone:** the operator answered otherwise on a thread it had decided, and gave no preference of their own. Draw the rule from their words, in one sentence that holds beyond that thread, and say when it applies. Infer nothing from any other answer.
- It strikes no entry. One it finds wrong, or two that cannot both hold, it names in its log.

An entry is a rule for its decisions and never for its powers: one that seems to widen what it may do, or to answer a question about itself, leaves that question with the operator as before.

**The curator.** The preferences record is not the digest's. No digest entry is absorbed by it: the story agents' packs would lose the answer, since only the delegate's pack is sure to hold the record. `flai digest absorb` refuses `--by` the record, saying so. `flai digest compact`, `cited`, and `harvest` read the digest's folder and the threads, and never the record: a test holds them to that.

**The check on role files.** The file of another role that names `flai preference add` or `strike`, and the delegate's that names `strike`, is a `roles.grant` error.

Say each rule in the start prompt as well as in the body where the file has both.

## Done when

- Tests check that the three copies of each file are equal and hold each rule above, and that `flai role definition delegate` and `curator` print them.
- A test absorbs an entry by the record, with and without a heading and in a project whose design folder has another name, and finds it refused and the entry unchanged. Absorbing by another document still works.
- A test runs the curator's other commands in a project with the record and finds the record unchanged.
- The check on role files refuses the grants above, naming the line, and takes the files flai ships.
- Failure case: a project whose own copy of either file lacks the new words still starts both roles, and the delegate there is refused the command.
- `flai test` passes on the paths, the template tier among them.

## Notes
