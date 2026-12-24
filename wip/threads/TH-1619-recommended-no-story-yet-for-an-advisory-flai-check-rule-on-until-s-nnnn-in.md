---
id: TH-1619
title: "Recommended: no story yet for an advisory flai check rule on 'until S-nnnn' in design and docs lines"
anchor:
  path: design/conventions/documentation.md
  heading: Project additions
status: open
participants: [orchestrator]
created: 2026-12-24T06:19:54Z
updated: 2026-12-24T06:19:54Z
---

# TH-1619 Recommended: no story yet for an advisory flai check rule on 'until S-nnnn' in design and docs lines

On design/conventions/documentation.md § Project additions.

## Entries

### 2026-12-24T06:19:54Z orchestrator
**Recommended:** draft no story now for an advisory `flai check` rule on "until S-nnnn" in a design or docs line. S-1059's planner proposed the rule on TH-1617. I am moving the question here so that TH-1617 can close and S-1059 can land.

- The project additions of this convention already ban "until S-nnnn". `docs.unstarted-story` (ADR-0324) already advises on any line that names a backlog or ready story.
- I-0525 was the only occurrence. S-1059 rewords its five rows and closes I-0525. S-1058's T-4504 is told to write gaps as "Gap: I-nnnn" and never as "until S-nnnn".
- If the form comes back, record it as a new issue with its instances. An issue that recurs earns its own remediation story, and the rule would be its fix.

S-1059's agent agrees (TH-1617). Answer otherwise if you want the rule as its own story now. It would go under E-0043 or a tooling epic, with code, a test, and a line in `design/system/flai-cli.md`.
