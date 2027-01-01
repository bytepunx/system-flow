---
id: T-4883
type: task
nature: feature
title: The design, the guides, and the template's changelog say what each class covers, how the operator turns one off, and who may not
status: backlog
parent: S-1135
owner: alex
created: 2027-01-01T01:54:56Z
updated: 2027-01-01T01:54:56Z
transitions: []
stream: S-1135
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md]
after: [T-4880, T-4881, T-4882]
---
# T-4883 The design, the guides, and the template's changelog say what each class covers, how the operator turns one off, and who may not

## Work

Describe what was built, in the present tense. It waits for the other three, since it says what the role file, the guard, and the page turned out to be.

- **The strategic agents' design.** Write the subsection "The delegate's settings" in place of the decision that stands there: the nine classes, that an absent one is on for this role alone and where that list lives, that an unreadable value is off, that a class grants no call, and who may change one. Keep to that subsection, since the stories after this one each have their own.
- **The CLI's design.** What `flai manifest set` takes for a class, and the guard's rule with what it does not see.
- **The guide to flai.** How to read and change a class in a shell.
- **The operator's guide.** In the delegate's section, what each class hands over, how to keep one, and that turning on the host action hands over every class that is not off.
- **The template's changelog.** The role file's new section and the flai release it needs.

Link to the table in one place rather than repeat it.

## Done when

- Each document says what flai does, checked against the commands' own output, and none names a story that has not started.
- The subsection in the strategic agents' design no longer reads as a decision about to be built.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
