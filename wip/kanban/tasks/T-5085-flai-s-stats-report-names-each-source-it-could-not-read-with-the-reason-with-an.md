---
id: T-5085
type: task
nature: improvement
title: flai's stats report names each source it could not read, with the reason, with an ADR
status: backlog
parent: S-1178
owner: alex
created: 2027-01-02T12:56:48Z
updated: 2027-01-02T12:57:10Z
transitions: []
stream: S-1178
tags: [cli]
touches: [flai/internal/statsread/statsread.go, flai/internal/statsread/statsread_test.go, flai/internal/statsread/testdata/good-report.json, flai/internal/metrics/metrics.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/storygit/committed.go, flai/internal/hostapi/reads_test.go, flai/cmd/stats.go, flai/cmd/stats_test.go, design/system/metrics.md, design/system/flai-cli.md, design/adrs/README.md, docs/users/flai.md, docs/users/flai-reference.md]
---
# T-5085 flai's stats report names each source it could not read, with the reason, with an ADR

## Work

It waits for no task.

`statsread.Read` in `flai/internal/statsread/statsread.go` reads what `flai stats` and the host API's `stats.get` compute the report from. When it cannot read git or the conflict log, it writes the error to its log and sets only a flag, so the report says that something is missing and never why. In a shell the log is on the screen. `flai serve` writes it to its own log, and the dashboard gets nothing. This is the cause I-0553 records.

**What the report adds.** A top-level key, `unread`: a list with one entry for each source that could not be read, `{source, reason}`, left out when there is none. The reason is the error's text. Carry it from `Read` through `metrics.Options` to `metrics.Report`.

| `source` | What the report then lacks |
|----------|----------------------------|
| `git` | `claims.drift` and the exact touches |
| `conflict-log` | the conflicts in `coordination`, and the send-backs in `rework` it feeds |
| `merge-queue-log` | `queue`, and the values in `rework` it feeds |
| `digest` | `digest` |

- Give the list in the table's order, whichever read ends first, since the reads run at once.
- A source that is missing, such as a project with no conflict log yet, is no entry, as it is no warning today.
- A conversation or a pull request's state that cannot be read is skipped on its own and its section is still drawn. It stays a warning in the log and gets no entry. So does the serve journal, which `stats.get` does not read.
- The text `flai stats` prints stays as it is. So do the warnings in the log, but for the words below.

**The words.** The dashboard shows a reason as it is, so it must not send the reader to a shell. Two errors of `CommittedKeyed` in `flai/internal/storygit/committed.go` end in `run flai in a git checkout with a branch and a commit on it`. Say what the project needs in place of that: a git checkout with a branch and a commit on it. Read the other sources' errors for the same fault.

**The record.** `design/system/metrics.md` is the contract between flai and the dashboard, so the key needs an ADR, which refines [ADR-0343](../../../design/adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md). Name `unread` and its sources in `metrics.md` § Data access, in the row of `flai stats` in `design/system/flai-cli.md`, in `docs/users/flai.md` under Flow metrics, and in the command's help, then generate `docs/users/flai-reference.md` again. The two golden reports are read on a host without git, so each gains the `git` entry: rewrite them, and check that nothing else in them changed.

## Done when

- [ ] A test reproduces I-0553 in flai: with a conflict log holding a line that is not JSON, and with no git, `stats.get` answers `unread` with the reason of each, the first naming the file and the line.
- [ ] Tests cover each of the four sources unread on its own, and all four at once in the table's order.
- [ ] Tests cover no entry and no key when every source is read, when the conflict log and the merge queue's log are missing, and when only one conversation is unreadable.
- [ ] A test holds the reasons for git to words with no command to type.
- [ ] `flai stats --json` prints the same list, its text is unchanged, and it warns of the same sources as before.
- [ ] The ADR is accepted and in the index, the documents name the key, and `flai test` on the changed paths passes.

## Notes
