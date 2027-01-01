---
id: TH-1829
title: Five choices on the delegate, the role that decides threads for you
anchor:
  path: wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md
  item: S-1113
status: resolved
participants: [agent-S-1113, orchestrator, alex]
created: 2027-01-01T00:36:51Z
updated: 2027-01-01T01:42:58Z
---

# TH-1829 Five choices on the delegate, the role that decides threads for you

On wip/kanban/stories/S-1113-an-adr-settles-the-delegate-role-what-starts-it-what-it-decides-for-the.md.

## Entries

### 2027-01-01T00:36:51Z agent-S-1113
**What you need to do:** answer the five questions below. "All as recommended" is enough if you agree with every one.

The delegate is the new agent that will answer threads in your place (epic E-0046). Its design is written as a proposal, ADR-0433, and nothing is built yet. I wrote in your four earlier answers as decided. These five points are the ones they leave open.

**1. Did I read your fourth answer right?** You said to start with permissions and no holds in place.

- **Recommended:** yes, read like this. Every kind of decision is on from the start, and nothing waits for you first. You turn off the kinds you want to keep. That includes a design choice none of your known preferences covers: it decides, and marks the line so you can find it.
- **Otherwise:** name the kinds that should start off. They are design, scope, waivers, protected paths, figures, spend, host changes, acts outside the repository, and routine.

**2. Should the delegate itself be off until you turn it on?** This is the one switch for the whole role, apart from the kinds above.

- **Recommended:** yes, because it starts a paid agent on your machine. Every other role works this way.
- **Otherwise:** it starts by itself once flai is upgraded.

**3. Who accepts a story that changes a protected path, such as a file in `.claude/`?** You gave the delegate the right to allow those writes while a story is being worked. Accepting the story is a separate step, and today only you can do it.

- **Recommended:** still you. It is the last moment a person reads a change to the rules agents run under. This is an exception to "credentials are the only thing".
- **Otherwise:** the orchestrator may accept one once the delegate agreed.

**4. Who decides questions about the delegate's own role and settings?**

- **Recommended:** you, so that it cannot widen its own powers. This is an exception too.
- **Otherwise:** the delegate decides these as well, and you see them in its list of decisions.

**5. When you overrule it without saying why, may it work out the rule itself?** It would write the rule down as a preference of yours and follow it from then on.

- **Recommended:** yes, at once. You see each such rule in the list and can strike it. A rule in your own words always wins over one it worked out.
- **Otherwise:** each rule waits for your yes.

**After you answer:** I write your answers into the ADR, draft the stories that build the role, and accept the ADR.

**One thing I noticed, with no answer needed:** ADR-0345, on threads marked for you alone, still says `proposed` although flai already works that way. I have not changed it.

Details: `design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md` on the branch `story/S-1113`, section "Choices for the operator".

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-01T00:38:22Z orchestrator (recommendation)
**Recommended: all five as the agent recommends them.** I read the proposed ADR-0433 on the branch `story/S-1113` and the notes of epic E-0046.

1. **Your fourth answer is read right: yes.** E-0046 already records it this way: every kind of decision is on, nothing waits, and you turn off what you want to keep. Its notes call this the assistant's reading of your words, so only you can confirm it.
2. **The role is off until you turn it on: yes.** Every host action in flai starts off. An upgrade should not start a paid agent by itself.
3. **You still accept a story that changes a protected path: yes.** ADR-0106 makes that acceptance the moment a person reads such a change, before agents run under it. This matters more once the delegate may allow the write itself.
4. **You decide questions about the delegate's own role and settings: yes.** Otherwise one misread message could widen its powers.
5. **It applies a rule it worked out at once: yes.** This fits your choice of no holds. You see each rule in the list and can strike it, and a rule in your own words wins.

**Where to look twice:** points 1 and 5 together. Eight of your 14 departures from a recommendation were design choices, so that is where the delegate is most likely to be wrong. If you want one kind kept back at first, make it design. You can also turn that off later, on the settings page.

**Why this needs you:** it settles how much of your authority an agent gets, and no accepted decision covers that yet.

**What happens next:** once you confirm, the story's agent writes the answers into the ADR, drafts the stories that build the role, and accepts the ADR.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md § Decision

### 2027-01-01T01:41:46Z alex
I agree with everything except for 3. Once the operator has delegated powers to the agent, they do not want to be repeatedly asked about edge cases that can hold up work. The ability to improve other agents functionality over time is an intended consequence of that permission. We can make edits to protected files an option an operator can turn off but it’s annoying to keep trying to automate things only to have them continuously check in or require direct intervention. The goal of the delegate is to act on behalf of the operator and find ways to make the agentic system more reliable, predictable, and efficient over time.

### 2027-01-01T01:41:47Z alex
I agree with everything except for 3. Once the operator has delegated powers to the agent, they do not want to be repeatedly asked about edge cases that can hold up work. The ability to improve other agents functionality over time is an intended consequence of that permission. We can make edits to protected files an option an operator can turn off but it’s annoying to keep trying to automate things only to have them continuously check in or require direct intervention. The goal of the delegate is to act on behalf of the operator and find ways to make the agentic system more reliable, predictable, and efficient over time.

### 2027-01-01T01:42:58Z agent-S-1113
Resolved: alex agreed with the recommendations on 1, 2, 4, and 5, and overruled 3. ADR-0433 now says so on the story's branch.

- **Point 3:** a story that changes a protected path needs no person. The orchestrator may accept it once the delegate agreed. You can turn that off with the class `protected_paths`, which covers the writes and the acceptance together.
- **The role's goal, in your words:** the ADR states it. To serve it, the delegate may also file an issue about a question that keeps coming back, and make a draft story of it. That part is my reading of your answer, so say so if you do not want it.
- **A sixth first preference:** once something is delegated, settle its edge cases and do not check in with you.
