---
id: TH-1801
title: "Record an issue: after S-1107, flai issue may still write text that breaks a markdown rule flai does not check"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-31T08:03:26Z
updated: 2027-01-02T09:15:58Z
---

# TH-1801 Record an issue: after S-1107, flai issue may still write text that breaks a markdown rule flai does not check

On design/system/flai-cli.md.

## Entries

### 2026-12-31T08:03:26Z orchestrator
**Recommended:** record this as a low-severity issue, with no story yet. It does not hold S-1107, which you approved and which is in the validating lane at `ffb083e`.

**What is wrong.** S-1107 makes `flai issue new`, `bump`, and `close` refuse text that flai's own markdown lint rejects. That lint covers only some of markdownlint's rules. MD011 (reversed link) and MD052 (undefined reference link) are not among them, and `.markdownlint.yaml` leaves both on.

**What could happen.** A note with code outside backticks, such as `f(x)[0]` or `args[i][j]`, may be accepted by flai and rejected by the project's lint. Committed to main, it could then stop stories in the validating lane, as I-0605 describes. ADR-0061 already accepts that flai checks only some rules. `docs/users/flai.md` does not mention the limit: it says flai refuses text "your project's markdown lint rejects".

**Way round it.** Put code in backticks. If such a line reaches main, correct it there.

**Fix, if you want one.** Add the two rules to `flai/internal/mdlint/mdlint.go`, or state the limit in `docs/users/flai.md`.

**How sure this is.** S-1107's verifier found it by reading the code. I checked that flai's list of rules lacks both and that the project's configuration does not turn them off. I have not confirmed that markdownlint rejects those two examples: `flai guard` refused the command I tried it with. Run markdownlint on them before building a fix.

### 2027-01-02T09:07:10Z delegate (decision)
Verdict: The two markdown rules flai does not check in an issue's text are recorded as an issue, with no story yet.

Class: routine

Choice: Recorded as I-0648, with no story yet. Before a fix is built, run markdownlint on the two examples, since nobody has shown that it rejects them. Until then, put code in an issue's note in backticks.

No act: nothing is left for the operator to carry out.

Passed over:

- Write a story now: the fault is not shown yet

Reason: Nobody has shown that the project's lint rejects such text, and backticks avoid it. Were it to reach main, it could stop stories from landing until the line is corrected, so it is worth recording. A first real case would earn it a story.

No source: this decision rests on none.

### 2027-01-02T09:15:58Z orchestrator
Resolved: The two markdown rules flai does not check are recorded as I-0648, with no story yet, as the delegate decided on 2027-01-02. Nothing was left to do.
