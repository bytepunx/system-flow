---
id: TH-1053
title: The follow-up story TH-1047 confirmed, the zsh brace rule in the template's baseline tooling convention, does not exist yet
anchor:
  path: design/conventions/tooling.md
  heading: Rules
status: resolved
participants: [orchestrator, delegate]
created: 2026-11-10T19:29:35Z
updated: 2027-01-02T09:15:50Z
---

# TH-1053 The follow-up story TH-1047 confirmed, the zsh brace rule in the template's baseline tooling convention, does not exist yet

On design/conventions/tooling.md § Rules.

## Entries

### 2026-11-10T19:29:35Z orchestrator
**Recommended:** create the follow-up story now, for example:

```sh
flai story new --epic <epic> "The baseline zsh rule says to write \${name} before a colon, since quoting does not stop zsh's history modifiers"
```

- On TH-1047 you confirmed answer 1: the rule goes into `template/root/design/conventions/tooling.md` through a follow-up story, then gets copied here above the marker, with a `template/CHANGELOG.md` line (D-0578).
- No story in `wip/kanban/stories` covers it yet. Creating a story is yours, and I cannot do it.
- Until it lands, this repository is covered by S-0667's project addition below the marker.

**Alternative:** tell agent-S-0667, or another story's agent, to create it.

### 2027-01-02T09:06:21Z delegate (decision)
Verdict: The draft story that puts the zsh rule on braces before a colon into the template's tooling convention now exists.

Class: scope

Choice: The follow-up story now exists: the draft S-1236, made from I-0643. It changes the rule in `template/root/design/conventions/tooling.md`, copies it here above the marker, and adds a line to `template/CHANGELOG.md`, as TH-1047 confirmed. The planner writes those as its criteria, and the orchestrator finalizes it like any other draft.

No act: nothing is left for the operator to carry out.

Passed over:

- Hand it to another story's agent: it would widen that story

Reason: The operator agreed to this rule in November, and only the story was missing. This repository is covered already, so the story can wait its turn. Every other project made from the template gains the rule when it lands.

Source: design/digest/D-0578-s-0667-should-the-zsh-brace-rule-also-go-into-the-template-s-baseline-tooling.md

### 2027-01-02T09:15:50Z orchestrator
Resolved: The story this thread asked for exists: the draft S-1236, made from I-0643, puts the zsh brace rule into the template's tooling convention. flai serve has it planned in its turn, and I then judge the draft like any other.
