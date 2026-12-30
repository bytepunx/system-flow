---
id: T-4671
type: task
nature: improvement
title: flai guard resolves a path's links before it takes it as one under the temporary folder, and judges a link made there by what it leads to
status: done
parent: S-1087
owner: alex
created: 2026-12-30T06:08:06Z
updated: 2026-12-30T06:37:00Z
transitions:
  - to: ready
    at: 2026-12-30T06:31:46Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T06:31:47Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T06:37:00Z
    by: agent-S-1087
stream: S-1087
tags: [flai]
touches: [flai/internal/guard/links.go, flai/internal/guard/links_test.go, flai/internal/guard/writes.go, flai/internal/guard/assist.go, flai/internal/guard/call.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/import.go, flai/internal/guard/push.go, flai/internal/guard/elsewhere.go]
after: [T-4670]
usage:
  source: log
  seconds: 313
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 151
      output: 9829
      cache_read: 796604
      cache_write: 34736
      cost: 0.6344
---
# T-4671 flai guard resolves a path's links before it takes it as one under the temporary folder, and judges a link made there by what it leads to

## Work

It waits for T-4670, which changes the same files and the same Go package.

- `temporary` compares the cleaned string. Resolve the path's links, as `resolved` in `guard_refusals.go` does for a file tool's path, and the temporary folder's own too, since `/tmp` is itself a link on macOS.
- `/dev/stdout`, `/dev/stderr`, and `/dev/fd/N` resolve into the hook's own `/proc`, not the command's. Pass them, `/dev/null`, `/dev/tty`, and `/dev/zero` by name, and resolve any other path under `/dev`, such as one in `/dev/shm`.
- A link the line makes is not there when the hook runs, and a hard link cannot be resolved later. So judge what a link leads to when it is made: the sources of `ln`, `ln -s`, `cp -l`, and `cp -s` whose link is under the temporary folder. One that leads outside it is judged as a write of the file it leads to. A relative source of `ln -s` is taken from the link's folder.
- `closed`, the assistant's list, uses `temporary` too: a link under `/tmp` to `system-flow.yaml` must not open it.

## Done when

- A test makes a link in a temporary folder to a file and to a folder outside it, and a write through each is refused to a role and to a read-only sub-agent; the same write passes before the change
- `ln -s <root>/system-flow.yaml /tmp/l && echo x > /tmp/l`, and the same with a hard link, are refused on the one line
- A link that leads nowhere, a loop of links, and a path whose folder does not exist yet are judged without an error, and the first two are refused
- `> /tmp/new/x`, `mkdir -p /tmp/a`, `2>/dev/null`, `> /dev/stderr`, and `ln -s /tmp/a /tmp/b` still pass
- With `run_commands` on, a write through a link under `/tmp` to a file `closed` names is refused
- `flai test` passes on the package

## Notes

- `resolved` joins the part it cannot resolve on as it stands, so a link that leads nowhere reads as a plain new file in its folder. A write through it makes the file it names, so it needs a check of its own.
- `t.TempDir` lies under the system temporary folder, so the tests' outside folder must be made elsewhere.
- The hook and the command run at different times, so a link another process makes between them is not seen. ADR-0361 names the same residual for a script file.
