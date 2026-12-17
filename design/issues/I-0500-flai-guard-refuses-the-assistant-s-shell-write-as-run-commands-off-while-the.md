---
id: I-0500
title: flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings
class: defect
status: open
count: 2
first_reported: 2026-12-17T04:40:18Z
last_reported: 2026-12-17T06:56:57Z
updated: 2026-12-17T08:26:21Z
---

# I-0500 flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings

## Description
flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings

## Instances

### 2026-12-17T04:40:18Z
Project: authstar.
The operator turned on every assistant permission and asked it to apply a prepared patch in another repository. The turn's note listed run_commands, commit_repos, and publish_repos as on, but flai guard refused 'patch -p1' saying roles.assistant.permissions.run_commands is off. The two disagree about the same setting, so the assistant could not act and the operator was asked again for a permission they had given.

### 2026-12-17T06:56:57Z
Project: authstar.
Same disagreement for a second permission. The operator says every assistant setting is on, and the turn's note listed run_commands, commit_repos, and publish_repos as on. Over three turns flai guard refused a shell 'patch' into another repository as run_commands off, then 'git -C <folder> add <paths>' in that repository as commit_repos off. Applying the patch had to be done by hand, and the commit and push of an upstream fix a story is blocked on are still waiting. It looks like the guard reads the assistant's permissions from a different place than the one that writes the turn's note and that the operator's settings change, so this is not limited to run_commands.

## Remediation

Story S-0980 remediates this issue, created from it at 2026-12-17T08:26:21Z.
