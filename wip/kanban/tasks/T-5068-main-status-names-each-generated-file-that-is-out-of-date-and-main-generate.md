---
id: T-5068
type: task
nature: improvement
title: main.status names each generated file that is out of date, and main.generate writes it again
status: backlog
parent: S-1173
owner: alex
created: 2027-01-02T12:34:08Z
updated: 2027-01-02T12:34:26Z
transitions: []
stream: S-1173
tags: [cli, dashboard]
touches: [flai/internal/check/fix.go, flai/internal/check/fix_test.go, flai/internal/check/check_docs.go, flai/internal/check/check_records.go, flai/internal/hostapi/main_generate.go, flai/internal/hostapi/main_generate_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-5067]
---
# T-5068 main.status names each generated file that is out of date, and main.generate writes it again

## Work

It waits for T-5067, since both write `design/system/flai-cli.md`. It uses nothing else of that task.

**When a file is out of date.** The ADR index and the issues summary are generated from the ADR files and the issue files. A hand edit of one of those, or of the generated file, leaves them different until an acceptance writes them again (ADR-0363). The operator has no way to do it before then but a shell.

**One judgement.** In `flai/internal/check/fix.go`, beside `Fix`, add a function that says for a repository which generated files are out of date, without running the rest of the check. For each it gives the rule, the path, and what differs, or the file that keeps it from being written and why. The rules `adr.index` and `issues.summary`, in `check_docs.go` and `check_records.go`, use the same comparison, so that the page and `flai check` never disagree. The findings keep their words, commands included, since they answer someone who typed `flai check`.

**The read.** `main.status`, in `flai/internal/hostapi/main_status.go`, answers that list for the main checkout as `generated`, empty when nothing is out of date. One whose source file cannot be read names that file and the reason, with its path relative to the project. One button is served for the whole list, while at least one of its files can be written and no rebase or merge waits. The board reads `main.status` too, and this reads every issue and ADR file, so measure what it adds on this repository, about a thousand files, and write the figure in the task's Notes. If the board's load feels it, have only the page ask for the list, by a parameter.

**The write.** Add the host API write `main.generate`, in `flai/internal/hostapi/main_generate.go`, registered as `main.switch` is. It takes nothing and needs no host action, by ADR-0429's rule for a method that changes only the main checkout. In flai serve's own process it writes again each file that is out of date, and no other.

- It commits nothing, as the three commands do. The next acceptance commits what is under the design folder.
- It answers the paths it wrote. With nothing out of date it writes nothing and says so, so that a second press does no harm.
- It refuses, changing nothing, while a rebase or a merge waits in the main checkout, as the other methods there do.
- When a source file cannot be read, it writes the other generated file all the same, and fails for that one naming the source file and the reason.

**The action.** Add a constructor to `flai/internal/actions/action.go`, with its `example` and its label as a constant, **Write them again**, followed through `run.status`. It asks nothing first, since it loses nothing that the source files do not hold.

List the method where a new one is listed: `contract_test.go` with no host action, `guardreads_test.go` as no read, and `METHODS` in `flaiover/src/lib/server/agent.ts` with the release that brings it. Describe it and the new part of `main.status` in `design/system/flai-cli.md`.

## Done when

- [ ] Tests of the judgement cover each file up to date, out of date, and with a source that cannot be read; the summary missing; a summary that differs only in its `updated:` line, which is up to date; and a project with no ADR folder and no issue.
- [ ] `flai check` and `flai check --fix` report and fix as before, and their tests pass unchanged.
- [ ] Tests of `main.status` cover `generated` empty, with a button, with only a source that cannot be read, which has no button, and while a rebase waits, which has none either.
- [ ] Tests of `main.generate` cover both files written and nothing else changed, nothing out of date, the refusals for a rebase and a merge, one source that cannot be read while the other file is written, and a folder that cannot be written.
- [ ] The action's test and the contract test pass with the new method, and `flai-cli.md` describes it.
- [ ] The time it adds to `main.status` on this repository is in the Notes, with what was decided from it.

## Notes
