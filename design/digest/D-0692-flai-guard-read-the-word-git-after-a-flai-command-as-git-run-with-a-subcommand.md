---
id: D-0692
title: "flai guard read the word git after a flai command as git run with a subcommand, so a strategic agent's flai command with an argument git followed by more words was refused; S-0858 makes the words after flai its arguments, but for flai kluster exec"
kind: cause
sources: [I-0426, S-0858, T-3663]
topics: [guard, flai, cli, go, code]
paths: [flai/internal/guard/guard_refusals.go, flai/internal/guard/curate_test.go, flai/internal/guard/guard_test.go]
date: 2026-11-29
status: absorbed
absorbed_by: "design/system/flai-cli.md#commands"
asked_again: []
cited: []
---

# D-0692 flai guard read the word git after a flai command as git run with a subcommand, so a strategic agent's flai command with an argument git followed by more words was refused; S-0858 makes the words after flai its arguments, but for flai kluster exec

I-0426 was closed on 2026-11-29. The curator's `flai digest new` with `--topic git --topic go` was refused as "runs only git's reads" (TH-1339): `Guard.refuse` took the word `git` among a flai command's arguments for git run with a subcommand, unless it was the last word.

The fix, from I-0426's Remediation:

```text
Fixed by S-0858 (T-3663): Guard.refuse in flai/internal/guard/guard_refusals.go no longer looks at the words after flai run with one of its commands, up to find -exec's ; or +, but for flai kluster exec, so the word git given as a flag's value is flai's argument, not git run with a subcommand
```

`TestTheCuratorsFlaiArgumentGitIsNotAProgram` and `TestAFlaiCommandsArgumentGitIsNotAProgram` reproduce it. Until the flai that serves a strategic agent carries S-0858, give `--topic git` as the last flag, or leave it out.

Sources: I-0426, S-0858, T-3663.
