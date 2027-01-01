---
id: T-4871
type: task
nature: remediation
title: The climbing link case of the guard's link test names a folder that is no link on macOS or Linux, and a new case covers a link made to a path that goes through another link
status: done
parent: S-1133
owner: alex
created: 2027-01-01T00:39:53Z
updated: 2027-01-01T00:55:35Z
transitions:
  - to: ready
    at: 2027-01-01T00:51:23Z
    by: agent-S-1133
  - to: in-progress
    at: 2027-01-01T00:51:24Z
    by: agent-S-1133
  - to: done
    at: 2027-01-01T00:55:35Z
    by: agent-S-1133
stream: S-1133
tags: [cli, tests]
touches: [flai/internal/guard/links_test.go]
usage:
  source: log
  seconds: 251
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 7
      output: 1533
      cache_read: 772575
      cache_write: 40421
      cost: 0.5086
    - model: claude-sonnet-5-6
      input: 10
      output: 3997
      cache_read: 121843
      cache_write: 44594
      cost: 0.1637
---
# T-4871 The climbing link case of the guard's link test names a folder that is no link on macOS or Linux, and a new case covers a link made to a path that goes through another link

## Work

`TestAWriteThroughALinkIsRefused` holds the case `ln -s ../../../../../../../../../etc/x TMP/l`. On macOS `/etc` is a link to `/private/etc`, so the refusal says `, which leads to /private/etc/x` after the path, and the words the test expects are not there.

- See the failure on Linux first. `/etc` is a folder there, but `/dev/fd` is a link to `/proc/self/fd`. Put `dev/fd/x` in place of `etc/x` in both strings of the case, run the test, and write what you saw in the narrative. It should fail for the planner and for the verifier, with `, which leads to` after the path, as in the macOS job.
- Then put `usr/x` there. `/usr` is a folder and no link on macOS and on Linux, so the refusal names the path alone on both. Do not use `/bin`, `/lib`, or `/var`: each is a link on one system or the other. Say why it is `/usr` in a short comment on the case.
- Add one case for what the old one met by chance on macOS, a link made to a path that goes through another link. Use `ln -s folder/x TMP/l`, which the refusal should name as `TMP/folder/x, which leads to OUT/x`. The test makes `TMP/folder` a link to `OUT` already, so this case needs no system folder.
- Change nothing in `flai/internal/guard/links.go`: the guard refuses the command on both systems, and its words are right on both.

The story's branch is not pushed before acceptance, so the macOS job cannot run on it. Stand in for macOS's linked temporary folder with a `TMPDIR` that is a link, as D-0616 says. Make it under `/tmp` with `mktemp -d`, never inside a git repository (D-0617), and no more than four folders deep, since the case climbs nine.

It waits for no task.

## Done when

- The climbing case names a path under `/usr`, and the new case is in the same table, so both are checked for the planner and for the read-only sub-agent.
- From `flai/`, `go test ./internal/guard/ -count=1` passes with the usual temporary folder, and again with `TMPDIR` a link to another folder.
- The failure case is covered: with `leads` in `links.go` changed for one run to return the file alone, the new case fails for the planner and for the verifier. The change is not committed.
- The narrative records the failure seen with `dev/fd/x`, the two passing runs, and the failing run with `leads` changed. It says that the macOS job itself first runs once the story is published.
- `flai test` passes on `flai/internal/guard/links_test.go`.

## Notes
