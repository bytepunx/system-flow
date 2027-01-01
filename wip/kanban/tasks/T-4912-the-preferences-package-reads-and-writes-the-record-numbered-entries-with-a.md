---
id: T-4912
type: task
nature: feature
title: "The preferences package reads and writes the record: numbered entries with a rule, when it applies, its threads, and whether it was stated or inferred"
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:25:44Z
updated: 2027-01-01T13:45:52Z
transitions:
  - to: ready
    at: 2027-01-01T13:40:31Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T13:40:31Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T13:45:52Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [flai/internal/preferences/preferences.go, flai/internal/preferences/preferences_test.go]
usage:
  source: log
  seconds: 321
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 454
      output: 10612
      cache_read: 1366782
      cache_write: 57601
      cost: 0.9482
    - model: claude-sonnet-5-6
      input: 62
      output: 42813
      cache_read: 2579684
      cache_write: 346760
      cost: 1.5531
---
# T-4912 The preferences package reads and writes the record: numbered entries with a rule, when it applies, its threads, and whether it was stated or inferred

## Work

Give the record its form in one package, `flai/internal/preferences`, which every other task reads. The record is `operator-preferences.md` in the `system` folder of the manifest's design folder. It is one markdown document with the front matter every design document has.

**An entry** is a heading that is its number alone, `### P-01`, and one list item for each field. The number alone in the heading gives each entry a link that never changes, whatever its rule says.

| Field | What it holds |
|-------|---------------|
| `Rule` | The rule, in one sentence on one line |
| `Applies` | When it applies |
| `Threads` | The threads it came from, at least one |
| `Kind` | `stated` or `inferred` |
| `Since` | The day it was written, which the list of recent inferences needs |

**A struck entry** moves below a second heading of the document, `Struck`, and gains who struck it, when, and why. It keeps its number, so a decision that cited it still leads to it, and no later entry takes that number. It no longer applies.

The package offers:

- **A reading of the record**: the entries that apply, those struck, and every problem found, each on its line. A project without the file has no entries and no problem.
- **Adding an entry**, which takes the next number, counting the struck ones, and makes the document when there is none.
- **Striking one.**

It refuses, writing nothing: a rule of more than one line or sentence; a field left empty; no thread; a kind that is neither of the two; the rule of an entry that still applies, word for word; a strike of a number that is unknown or struck already; any text with a secret's shape, without repeating it; and every write to a record that has a problem, naming the problem. The check for a secret is `flai/internal/secretshape`, which S-1136 writes.

Two writers at once must not take one number or lose an entry. Keep text a person wrote between the entries as it is.

The package imports neither the threads package nor the check, since both will import it. Whoever calls it says which threads exist.

## Done when

- Tests add, read, and strike entries, and read each back with every field, in a project with the record, without it, and with a design folder of another name.
- Tests cover each refusal above and find the file unchanged, or still absent.
- Tests read a broken record: no thread, a repeated number, one repeated among the struck, each field missing, a field given twice, and no front matter. Each gives its problem and its line, and the sound entries are still read.
- A test strikes the highest number and finds the next entry above it.
- A test adds from two goroutines at once and finds both entries, with two numbers.
- What it writes passes the markdown lint.
- `flai test` and `flai test race` pass on the paths.

## Notes
