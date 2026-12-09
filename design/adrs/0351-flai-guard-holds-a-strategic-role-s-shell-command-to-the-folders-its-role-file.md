---
id: ADR-0351
title: "flai guard holds a strategic role's shell command to the folders its role file lets it edit, as it holds its Edit and Write"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0141, ADR-0207]
topics: [cli, analysis, planning, orchestration]
---

# ADR-0351 flai guard holds a strategic role's shell command to the folders its role file lets it edit, as it holds its Edit and Write

## Context

[ADR-0141](0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md) has `flai guard` refuse a read-only sub-agent a shell command that writes a file outside the system temporary folder. It left the strategic agents' calls as they were.

A strategic role's own calls are held by its role file ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). The guard passes the role's `Edit`, `Write`, and `NotebookEdit` only on a file under a folder the file's `files` names: the analyzer's `{design}/analysis/`, and none for the planner, the orchestrator, and the curator. Its shell line is judged for its `flai` and `git` commands alone. So a role could write any file of the checkout with `sed -i`, `tee`, `cp`, or a redirection, and the file tools' rule held only as long as the model kept to them. [ADR-0099](0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md) and [ADR-0247](0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md) name this as a risk. The analysis of 2026-12-02 recorded it as I-0443.

## Decision

`flai guard` holds a strategic role's own shell command to the folders its role file lets it edit, by the rule that holds its `Edit` and `Write`.

- **Who.** Every session whose `FLAI_ROLE` a role file holds: the planner, the orchestrator, the analyzer, the curator, and a role a project defines. Its sub-agents keep ADR-0141's rule.
- **What is a write.** What ADR-0141 counts: a redirection to a file, `tee`, `sed -i`, `perl -i`, `cp`, `mv`, `rm`, `touch`, `mkdir`, `rmdir`, `truncate`, `ln`, `install`, `patch`, `dd of=`, and a formatter's write flag, past assignments and wrappers, inside a shell's `-c` script, `eval`, and `find -exec`. Every file a simple command writes is judged, not only the first.
- **What passes.** A file under the system temporary folder, `/tmp`, or `/dev`, as for a read-only sub-agent. A descriptor duplication, such as `2>&1`. Any other file passes only when the role file's `files` names a folder it lies under, as for `Edit`: the analyzer may write under `{design}/analysis/` through the shell. The planner, the orchestrator, and the curator, whose files name no folder, write nowhere else.
- **Paths.** A relative path is taken from the project's root, as the file tools' paths are, and resolved with symbolic links followed. A variable is not expanded, so `> "$TMPDIR/x"` is refused.
- **Refusal.** The guard exits 2 with the role's refusal, naming the command, the file, and the folders the role may edit, as a refused `Edit` names them.
- **Unchanged.** A role's `flai` and `git` commands are judged as before. A redirection to `/dev/null` or a descriptor duplication still neither allows nor refuses them.

## Consequences

- A strategic role cannot write a file of the checkout through the common shell forms that the file tools would refuse it. Its role file's `files` is the one boundary for both.
- A write the guard does not see still passes: one made by an interpreter or a script, such as `python -c`, `make`, or a script under `scripts/`, and one through a variable the guard does not expand.
- A role whose role file cannot be read, while `RoleProblem` holds, is refused every shell write outside the temporary folder, as it is every `Edit`.
- The template and this repository need no settings change: the guard hook already runs before `Bash` for every role.

## Alternatives considered

- **Refuse a role every shell write outside the temporary folder.** The analyzer writes its report with the shell as well as with `Edit`; one boundary from the role file serves both.
- **A sandbox for the role's session.** The harness offers none per session, and the container of ADR-0247 mounts the checkout read-write.
- **Leave it to the role's prompt.** The guarantee would rest on the model following it, which ADR-0060 rejected.
