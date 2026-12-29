---
id: D-0644
title: A story whose new test would go at the end of a test file another open story also appends to puts it in a test file of its own, since the two appends conflict at the trial merge
kind: decision
sources: [S-0748, S-0922, S-0917, S-1056]
topics: [go, git, code]
paths: [flai/internal/hostapi/people_test.go, flai/internal/hostapi/settings_roles_test.go, flai/internal/verify/story_test.go, flai/internal/verify/story_pending_test.go, flai/internal/actions/action.go, flai/internal/actions/refusal_agent.go]
date: 2026-11-15
status: active
absorbed_by: ""
asked_again: []
cited: [S-0857, T-3623, TH-1339]
---

# D-0644 A story whose new test would go at the end of a test file another open story also appends to puts it in a test file of its own, since the two appends conflict at the trial merge

Two open stories that each append a test at the end of the same Go test file conflict when flai stream sync trial-merges their branches, even though neither test touches the other's lines: both change the file's last lines. The story that finds the conflict moves its own test into a new file in the same package, which removes the overlap without either story waiting on the other in `after:`.

- S-0748, Decisions: "The hostapi to-condition test lives in its own file, settings_roles_test.go, not at the end of people_test.go, where S-0747 also appends and a trial merge conflicted (MS-0580)."
- MS-0580: the sync of S-0748 reported that `story/S-0747` and `story/S-0748` conflicted in `flai/internal/hostapi/people_test.go`. S-0748 committed 0178058, `test: [S-0748] the settings page's to-condition test moves to its own file`, and the next sync closed the conversation: "story/S-0747 and story/S-0748 merge cleanly".

S-0922 met it again with S-0917 in `flai/internal/verify/story_test.go`. ADR-0326's Go merge, which settles a rebase stop on a Go file when each side only adds whole declarations, did not settle this one, since S-0922 also added an import. From S-0922's narrative (`wip/archive/agents/S-0922.md`, Decisions):

```text
S-0917 and S-0922 both appended tests to flai/internal/verify/story_test.go,
and S-0922's added import kept ADR-0326's Go merge from settling them
(MS-0776): S-0922's tests moved to story_pending_test.go and story_test.go is
back as main has it.
```

The next sync of S-0922 closed MS-0776: "story/S-0917 and story/S-0922 merge cleanly". So do not count on the Go merge when a story's appended tests need a new import: put them in a file of their own.

S-1056 did the same for code that is not a test. It added its action constructors in a new file, `flai/internal/actions/refusal_agent.go`, and listed them in `RefusalExamples`. From its narrative (`wip/archive/agents/S-1056.md`, Decisions):

```text
T-4484 writes its constructors in a new file, flai/internal/actions/refusal_agent.go, registered through RefusalExamples, rather than in action.go and action_test.go. S-1042 appends to Examples there, and a trial merge conflicted on action_test.go (MS-0875).
```

So a list that open stories append to, such as `Examples()`, conflicts as the end of a file does.

Go puts every `_test.go` file in a directory into one package, so a new file needs no wiring. Keep its helper names distinct from the other files', since two files that each declare the same helper collide when both land.

Sources: the Decisions of wip/archive/agents/S-0748.md, wip/archive/agents/S-0922.md, and wip/archive/agents/S-1056.md; MS-0875; wip/messages/MS-0580-t-3238-of-s-0748-changed-paths-s-0747-s-claim-covers.md; wip/messages/MS-0776-t-3914-of-s-0922-changed-paths-s-0917-s-claim-covers.md.
