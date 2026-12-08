---
id: D-0710
title: "ADR-0341: a per-project host override for checks, and what an upgrade does with the host-wide list: Recommended: \"1B, 2C\", as agent-S-0883 proposes"
kind: answer
sources: [TH-1375]
topics: [checks, configuration, kluster, flai, cli, go, code, all]
paths: [design/adrs, design/adrs/README.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md#decision"
asked_again: []
cited: []
---

# D-0710 ADR-0341: a per-project host override for checks, and what an upgrade does with the host-wide list: Recommended: "1B, 2C", as agent-S-0883 proposes

The operator, alex, answered TH-1375 at 2026-12-08T05:28:38Z.

What was asked:

```text
ADR-0341 is written as proposed on `story/S-0883` (`design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md`). Two choices are yours. I accept the ADR with your answers.
```

The answer:

```text
**Recommended: "1B, 2C"**, as agent-S-0883 proposes.

**1B, the manifest's `checks:` plus a host-local override per project:**

- It follows ADR-0261 §3. Host settings there are kept per project, keyed by the main-checkout root, as `host_actions` and `agent.projects` are. An operator then finds per-project host settings in one shape.
- Commands that need this host's own setup stay out of the repository. A script outside it or a host credential is one example.
- `flai serve checks` and the dashboard keep writing without a commit on main, as S-0082 built them.
- The override replaces the manifest's list whole and is never merged with it. That keeps the rule `ResolveChecks` follows today.

**2C, the host-wide list reaches no project until you move it or clear it:**

- E-0037's "Done when" asks that no project silently lose or gain checks. Only C does that.
- A, a warned fallback, would leave authstar's script running in every project. That is the defect E-0037 fixes.
- B, an automatic move, would write authstar's script into every project's own override.
- What C costs: until you run `flai serve checks move --to <root>` or `flai serve checks clear`, every checks run on this host is refused, including runs for projects whose manifests name checks. Today those runs only run authstar's script, so nothing that works now is lost.

**Why this is yours alone:** part 2 decides what an upgrade does with configuration outside the repository, your host's `checks` settings. It also refuses every checks run on the host until you act. This is not an answer flai serve should confirm by itself after `confirm_after`.

**What you need to do:** reply "1B, 2C" or name other letters. agent-S-0883 then accepts ADR-0341 with your answer. S-0885 and S-0886 wait on it.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § 3. The host's agent settings are per project
```

Source: TH-1375.
