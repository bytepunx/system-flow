---
id: T-4672
type: task
nature: improvement
title: flai guard finds the files curl, wget, tar, unzip, make's own files, and other programs that write by a flag
status: backlog
parent: S-1087
owner: alex
created: 2026-12-30T06:08:28Z
updated: 2026-12-30T06:08:28Z
transitions: []
stream: S-1087
tags: [flai]
touches: [flai/internal/guard/writers.go, flai/internal/guard/writers_test.go, flai/internal/guard/writes.go, flai/internal/guard/roles_test.go]
after: [T-4671]
---
# T-4672 flai guard finds the files curl, wget, tar, unzip, make's own files, and other programs that write by a flag

## Work

It waits for T-4671, which changes the same Go package and settles which paths pass.

Have `operands` name the files these programs write, from a new file `writers.go`, each read as the program reads its flags, clusters and glued values included:

- `curl`: `-o`, `-O`, `--output-dir`, `-D`, `-c`, `--trace`, and `--trace-ascii`. With none it writes no file. `-K` reads its flags from a file, which the guard cannot see.
- `wget`: its working folder unless `-O` or `-P` names another; `-O -` and `--spider` write none.
- `tar`: the archive `-c`, `-r`, or `-u` writes, and the folder `-x` extracts into, which is the working one without `-C`; `-t` writes none, and `-f -` and `-O` write no file. Old style, as in `tar xzf`, counts.
- `unzip` and `zip`, `gzip`, `gunzip`, `bzip2`, and `xz` in place, `rsync`, `scp`, `split`, `csplit`, `sort -o`, `uniq`'s second operand, and `yq -i`.
- `sed`'s `w` command and flag, in the script that `-e` or the first operand gives, whether or not `-i` is given.
- `make`, as the ADR of T-4669 settles.

A file whose name the program takes from its input, as `curl -O` and `tar -x` do, is judged by the folder it goes into.

## Done when

- A table test gives each program's flags, apart, glued, and in clusters, with the files each writes, and none for each reading form named above
- `curl -sS <url> | jq .`, `tar -tzf x.tgz`, `sort x`, `gzip -dc x.gz`, and `sed -n '/w/p' x` pass for a role: `sed` runs in most sessions, so a false finding there costs most
- A flag with its value missing, as in `curl -o`, is read without a panic
- `curl -K x`, and a name held in a variable, are refused under the write rule, as a file the guard cannot tell
- A role's `curl -o design/x.md <url>` is refused, and `curl -o /tmp/x <url>` passes
- `flai test` passes on the package

## Notes
