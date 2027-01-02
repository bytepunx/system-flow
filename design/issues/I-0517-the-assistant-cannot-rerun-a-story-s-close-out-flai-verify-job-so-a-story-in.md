---
id: I-0517
title: The assistant cannot rerun a story's close-out (flai verify --job), so a story in review held as verify_stale goes back to the operator's shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-22T12:12:31Z
last_reported: 2026-12-22T12:12:31Z
updated: 2027-01-02T09:00:24Z
---

# I-0517 The assistant cannot rerun a story's close-out (flai verify --job), so a story in review held as verify_stale goes back to the operator's shell

## Description
The assistant cannot rerun a story's close-out (flai verify --job), so a story in review held as verify_stale goes back to the operator's shell

## Instances

### 2026-12-22T12:12:31Z
Project: authstar.
The operator moved a story back to review after a stale send-back and asked why it was still held. The merge queue held it because its last passing close-out was one commit behind the branch head, a one-line docs fix. The assistant resolved the thread that also held it, but flai guard refused flai verify <story> --job because the assistant's role file lists no such call. No story agent was running to do it either. So the operator had to run the close-out from a shell. A rerun of the close-out as a flai serve job changes nothing in the repository, so the assistant could be allowed it.

## Remediation

Story S-1209 remediates this issue, created from it at 2027-01-02T09:00:24Z.
