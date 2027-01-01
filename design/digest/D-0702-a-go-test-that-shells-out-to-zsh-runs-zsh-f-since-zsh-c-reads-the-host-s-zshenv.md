---
id: D-0702
title: "A Go test that shells out to zsh runs zsh -f, since zsh -c reads the host's ~/.zshenv, which here prints terminal escapes before any output and fails the test"
kind: cause
sources: [S-0866, I-0439, S-0899]
topics: [flai, go, code, testing]
paths: [flai/cmd/kluster_test.go, design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md]
date: 2026-12-02
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0702 A Go test that shells out to zsh runs zsh -f, since zsh -c reads the host's ~/.zshenv, which here prints terminal escapes before any output and fails the test
