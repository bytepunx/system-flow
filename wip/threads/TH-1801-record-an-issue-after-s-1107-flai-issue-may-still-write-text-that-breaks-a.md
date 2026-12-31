---
id: TH-1801
title: "Record an issue: after S-1107, flai issue may still write text that breaks a markdown rule flai does not check"
anchor:
  path: design/system/flai-cli.md
status: open
participants: [orchestrator]
created: 2026-12-31T08:03:26Z
updated: 2026-12-31T08:03:26Z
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
