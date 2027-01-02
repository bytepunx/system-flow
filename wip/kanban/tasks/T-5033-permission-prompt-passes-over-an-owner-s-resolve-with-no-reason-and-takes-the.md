---
id: T-5033
type: task
nature: remediation
title: permission_prompt passes over an owner's resolve with no reason and takes the allow that follows it
status: backlog
parent: S-1164
owner: alex
created: 2027-01-02T11:50:07Z
updated: 2027-01-02T11:50:07Z
transitions: []
stream: S-1164
tags: [cli]
touches: [flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go]
after: [T-5032]
---
# T-5033 permission_prompt passes over an owner's resolve with no reason and takes the allow that follows it

## Work

It waits for T-5032, whose ADR decides what a resolve answers.

- In `flai/internal/threads/permission.go`, export the words an entry says apart from the note `threads.Resolve` writes: none for `Resolved.`, the reason for `Resolved: <reason>`, and the entry's own text for any other. A reply made in the same second as a resolve joins its entry, so `Resolved.` followed by a paragraph `allow` is one entry, which says `allow`.
- In `flai/internal/ask/ask.go`, have `said` read those words, and have `answerOn` pass over an owner's entry that has none. The reason given to the agent is the owner's words, without the `Resolved:` that flai wrote. The loop over an overrule, `overruled`, reads through `said` too, and a resolve after an overrule still changes nothing unless its reason begins with a word that allows or refuses.
- Mark the reading `stranded` when the owner's resolve with no reason is the newest entry, so that `look` asks again once per hold. `askAgain` says today "The confirmation above is no answer": give it words of its own for a resolve.
- At the bound, have `Hold` read how the thread stands. When it is resolved, the refusal says that the thread is resolved without an answer and that the same write made again asks on a new thread, in place of "The thread stays open".
- Leave `Request.Text` as it is. flai finds an earlier ask by that text, so changing it would ask every open request once more on a new thread.
- Bring the comments on `Hold`, `answerOn`, and the package, and the tool description in `permissionPromptText`, into line.

## Done when

- [ ] A test reproduces TH-1765: the agent asks, the owner resolves with no reason and then replies `allow`, and the write goes through, both while it is held and when it is made again after the bound. It fails on the code before this task.
- [ ] Tests cover a resolve with a reason while the write is held: `allow` lets it through, and other words refuse it with those words alone as the reason.
- [ ] Tests cover `Resolved.` and a reply joined in one second, for `allow` and for a refusal.
- [ ] Tests cover a resolve with no reason and nothing after it: the write is not decided by it, the thread is `open` again with one entry asking for a plain `allow`, and a second such resolve in the same hold adds no second entry. The refusal at the bound then says the thread is resolved, and the same write made again asks on a new thread.
- [ ] Tests cover a resolve by someone who may not answer, which decides nothing, the case where no owner is named, a refusal of the owner's before the resolve, which stands, and a thread that cannot be written when the agent asks again, which leaves the write held and logs a warning.
- [ ] The tests of a plain answer, a confirmation, the delegate's decision, and an overrule pass unchanged.
- [ ] `flai test` passes on the changed paths.

## Notes
