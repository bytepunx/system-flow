---
id: D-0702
title: "A Go test that shells out to zsh runs zsh -f, since zsh -c reads the host's ~/.zshenv, which here prints terminal escapes before any output and fails the test"
kind: cause
sources: [S-0866, I-0439]
topics: [flai, go, code]
paths: [flai/cmd/kluster_test.go]
date: 2026-12-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0702 A Go test that shells out to zsh runs zsh -f, since zsh -c reads the host's ~/.zshenv, which here prints terminal escapes before any output and fails the test

S-0866's `flai test` on `flai/cmd` failed twice, about five minutes each, on `TestKlusterEnvQuotesForTheShell` in `flai/cmd/kluster_test.go`, a test the story did not touch. `zsh -c` read the operator's `~/.zshenv`, changed that morning, which prints terminal escapes before any output, so the test's comparison of the shell's output failed.

S-0866's narrative records the decision:

```text
Added T-3696: flai test on ./cmd failed on TestKlusterEnvQuotesForTheShell because the host's ~/.zshenv prints terminal escapes under zsh -c; the test now runs zsh -f. Recorded as I-0439.
```

So a test that runs zsh passes `-f`, which reads no startup file, as `kluster_test.go` now does. Any other test that shells out to zsh, or to a shell that reads the operator's startup files, can fail the same way on this host; S-0866 found no other `exec.Command("zsh"` in `flai/cmd`. I-0439 records the friction and is open. It also stopped S-0865's close-out at integration until S-0866 was accepted.

Sources: S-0866 (`wip/archive/agents/S-0866.md` § Decisions), [I-0439](../issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md).
