---
id: ADR-0422
title: "A list that several stories add to is kept so that each addition is a unit of its own: a top-level declaration in Go, a line of one sorted table in the dashboard, a list item in a design document"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0326]
topics: [flai, flaiover, code, workflow]
---

# ADR-0422 A list that several stories add to is kept so that each addition is a unit of its own: a top-level declaration in Go, a line of one sorted table in the dashboard, a list item in a design document

## Context

A story that adds a host API method adds to several lists, and every such story adds to the same ones. [I-0551](../issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md) records what that cost E-0043: S-1042, S-1045, and S-1046 were sent back from `validate` five times (TH-1644, TH-1645, TH-1647, TH-1649, TH-1652) on conflicts in which each side had only added. Their rework came to 3 hours 50 minutes.

The lists, as they stood:

| List | File | Where an addition went |
|------|------|------------------------|
| `writeTables` | `flai/internal/hostapi/action_spec.go` | The last of four lines that held 14 calls |
| `Examples` and the constructors above it | `flai/internal/actions/action.go` | The end of each |
| The constructors' test cases and the methods the examples name | `flai/internal/actions/action_test.go` | The end of each |
| `good`, `refused`, and `coveredSpecs` | `flai/internal/hostapi/writes_test.go` | The end of each |
| `needs` | `flai/internal/hostapi/contract_test.go` | The end |
| `REQUIRED_METHODS` | `flaiover/src/lib/server/agent.ts` | Its group, or the end |
| `METHOD_RELEASES` | `flaiover/src/lib/server/agent.ts` | The end, since it was in release order |
| The row of `flai hostapi` | `design/system/flai-cli.md` | Inside one line of 31 KB |

A rebase that stops on a Go file merges it by top-level declarations when each side only adds whole ones ([ADR-0326](0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md)). An entry added inside `writeTables` or `Examples` changes a declaration, so that merge refused each of these files.

One list that every host API story adds to is in none of the five threads: `hostAPIWrites` in `flai/internal/hostapi/guardreads_test.go`. It is long, sorted by method, and has one method on a line.

## Decision

**A list that several stories add to is kept in a form in which each addition is a unit of its own that flai's rebase can place without judgement.** The form follows from the file:

1. **In Go, the list is assembled from top-level declarations.** Each entry is a declaration of its own, beside the code it is about: a table of host API writes registers itself in the file that defines it, an action's example and its test case stand beside its constructor and in a declaration each, and a table's rows in the write tests are registered with it, in the test file of the file that defines it, or in `writes_test.go` where that file has none. A story that adds a write adds a table for it, of one method when it has one, also where the file has a table already: an entry added inside a table changes that table's declaration. Two stories that add in different files never meet. Two that add in one file each add whole declarations, which ADR-0326's merge settles. No comment stands on its own between two declarations of such a file, since that merge refuses a file that has one.
2. **In the dashboard, the methods it asks for and the release that brings each are one table, sorted by method, one method on a line.** The release is a value of the row and no longer sets its place, so no addition goes last because it is new. A test holds the order.
3. **In a design document, each host API method, or each family of methods described together, has a list item of its own**, sorted by method, in place of a share of one table row.

This refines ADR-0326, which merges whole declarations: it says that a shared list in Go is written so that the merge applies. The project's part of [code-quality.md](../conventions/code-quality.md) says where a host API story adds each thing.

## Consequences

- Two stories that each add a write to the host API in this form land one after the other with nothing left to settle, whether their tables are in files of their own or in one file. `flai/internal/hostapi/additions_test.go` replays the recorded pairs on real branches, with the old lists as its control.
- An entry is found beside the code it is about. No one place lists every table or every example, so tests take over what a reader checked by eye: a method in two tables, a constructor with no example, a row out of order.
- The order in which Go files register is not a contract, and nothing may rest on it.
- When flai is too old for the dashboard, the banner names the missing methods in order of name.
- These conflicts stay possible, and the merger or the story's agent settles them ([ADR-0400](0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md), [ADR-0401](0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md)):
  - Two methods whose names are neighbours in the dashboard's table, or in `hostAPIWrites`, whose comments gofmt aligns: a method with a name longer than any there moves every line of it. The rebase settles a stop whole or leaves it whole, so such a stop also names the files that it would have merged alone.
  - Two reads with nearby names in `HostAPIReads`, in `flai/internal/guard/guard_tables.go`. That list is sorted but holds several methods on a line. None of I-0551's instances names it, so it is left as it is.
  - Two reads whose tables are added to the one line of `MethodsFor` in `flai/internal/hostapi/hostapi.go` that joins them. None of the instances names it either.
  - Two stories that each add a field to `Host` in `flai/internal/hostapi/writes_actions.go`, or the line that sets it, at one place. It is one declaration, and none of the instances names it.
  - Two stories that change the imports of one Go file, or an entry that is there already. The tables made before this decision stay as they are, so a method added inside one of them counts as such a change.

## Alternatives considered

- **One entry on a line, with a trailing comma, and no other change.** I-0551 proposes it. Two additions after the same last line are still two changes at one place, and git stops on them.
- **Sort the short lists.** I-0551 proposes it. In a list of a dozen entries, additions still meet: `design.init` and `forge.push`, the pair of TH-1649, had the same two neighbours in a sorted `METHOD_RELEASES`, and so had `designSpecs` and `forgePushSpecs` in a sorted `writeTables`. Sorting works for the dashboard's table because, joined with `REQUIRED_METHODS`, it has more than 150 rows.
- **Leave the stops to the merger.** I-0551 proposes it, and ADR-0400 built it since. It needs no change to the lists, but each stop costs a model run and another close-out. It stays the way out for what is left.
- **A merge of lists in `flai/internal/storygit`, which keeps both sides' entries.** It would have to know the syntax of each list, in Go, TypeScript, and markdown. ADR-0326 rejected keeping both sides of git's hunks, since a hunk can split a declaration.
- **`merge=union` in `.gitattributes`, as `CHANGELOG.md` has.** Union keeps both sides' lines whatever they are, so a changed line is kept twice and a file of code may no longer parse.
