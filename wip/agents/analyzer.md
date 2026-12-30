---
kind: analyzer
accrued_cost: 88.1242
accrued_seconds: 6282
tasks_completed: 9
last_run: 2026-12-30T05:55:54Z
---

# Analyzer activity

flai writes this document, one entry per activity, newest last; do not edit it by hand.

## Log

### 2026-10-15T22:49:08Z

- Summary: Wrote `design/analysis/2026-10-15-bottlenecks.md` (focus bottlenecks, window 2026-09-15 to 2026-10-15, active, indexed in `design/analysis/README.md`) with four findings and filed I-0150 (review waits of 259 h when the orchestrator's acceptance stops), I-0151 (pending recommendations waiting 25 to 113 h on the operator, S-0391 waiting now on TH-0461), I-0152 (folder-wide touches and `after` hubs holding up to 10 ready stories with 3 of 5 lanes free), and I-0153 (impression: ready stories unheld and unpulled 75 h each); `flai check` and the markdown lint pass.
- Trigger: asked
- Items: I-0150, I-0151, I-0152, I-0153
- Seconds: 454
- Cost: 5.0040 USD, estimated

### 2026-11-07T08:18:10Z

- Summary: Wrote `design/analysis/2026-11-07-all.md` (focus all, window 2026-10-08 to 2026-11-07, active, indexed in `design/analysis/README.md`) with 18 findings, filing I-0284 to I-0298 (confirmed cost-of-delay inputs waiting on `set_cost_of_delay` off, `after` chains holding ready stories 56 to 196 h a week, touches exact in 16 percent of stories, one-story merge-queue batches at 2.95 verifications per landing, three idle days on an all-draft backlog, guard refusing the orchestrator's `git tag` reads, a NUL byte in the serve journal dropping the Close-outs section, `publish` inert under judgement, no analysis schedule, stale design sentences, raw-HTML rendering in flaiover, the close-out job running worktree scripts on the host, a usage-limit refusal recorded as a failed `permission_prompt` check, tag-pinned CI inputs and two lockfiles, five files over 2,000 lines) and bumping I-0230, I-0246, I-0257, and I-0268; `flai check` and the markdown lint pass.
- Trigger: formula analysis-cadence S-0584
- Items: I-0230, I-0246, I-0257, I-0268, I-0284, I-0285, I-0286, I-0287, I-0288, I-0289, I-0290, I-0291, I-0292, I-0293, I-0294, I-0295, I-0296, I-0297, I-0298
- Seconds: 793
- Cost: 15.4957 USD, estimated

### 2026-11-16T06:17:09Z

- Summary: All links resolve, `flai check` reports nothing on the analysis folder, and the markdown lint passes with 0 errors. The report is `active`, indexed, and its nine issues are filed and linked. (report design/analysis/2026-11-16-all.md)
- Trigger: formula analysis-cadence S-0803
- Items: I-0386, I-0387, I-0388, I-0389, I-0390, I-0391, I-0392, I-0393, I-0394
- Seconds: 889
- Cost: 11.3293 USD, estimated

### 2026-11-27T22:48:56Z

- Summary: Report written: `design/analysis/2026-11-27-all.md` (focus all, window 2026-10-28 to 2026-11-27), indexed in `design/analysis/README.md`; it filed I-0411 (the curator's unlinted digest entries on main refused every acceptance for three days), I-0412 (666 orchestrator restarts in 14 h on an expired login, no hold or thread), I-0413 (a passed close-out or resolve job starts no orchestrator, so S-0839 and S-0843 waited six days), I-0414 and I-0415 (S-0811's three send-backs on one shared sentence and the `--keep-removal` only the operator can give; folded with S-0811's I-0408 and I-0410 at its acceptance), impressions I-0416 (MCP HTTP agent identity is a header), I-0417 (host config written 0644 with a notify URL that may carry a secret), and I-0418 (goreleaser hooks run tidy and tests with the signing key in the environment), and bumped I-0388 (13 close-outs interrupted by auto-upgrade since 2026-11-16) and I-0390 (nine more design sentences the code does not match); lint and `flai check` are clean, and the 26 uncommitted digest files on main, one failing MD028, are the operator's first item.
- Trigger: formula analysis-cadence S-0850
- Items: I-0388, I-0390, I-0411, I-0412, I-0413, I-0414, I-0415, I-0416, I-0417, I-0418
- Seconds: 853
- Cost: 14.5219 USD, estimated

### 2026-12-02T20:13:29Z

- Summary: Wrote `design/analysis/2026-12-02-all.md` (window 2026-11-02 to 2026-12-02, active, indexed in `design/analysis/README.md`): a harness name saved from the dashboard stalled S-0864's weekly analysis 62 h (I-0440), flai serve confirmed a recommendation only the operator could carry out (I-0441), the board ran dry 81 h with 18 open issues no story carries (not filed), and three guard and MCP risks read from the code, not run (I-0442 and I-0443 filed, I-0416 bumped); also bumped I-0390 and I-0391; nothing committed.
- Trigger: formula analysis-cadence S-0864
- Items: I-0390, I-0391, I-0416, I-0440, I-0441, I-0442, I-0443
- Seconds: 744
- Cost: 8.3511 USD, estimated

### 2026-12-07T06:10:09Z

- Summary: Wrote design/analysis/2026-12-07-all.md (focus all, 2026-11-07 to 2026-12-07): five of fourteen close-outs ran two or three rounds because main moved under them, once for digest entries alone (filed I-0444); the board ran dry again with 18 open issues no story carries; each starved-board notice starts an orchestrator run that can do nothing (filed I-0445); bumped I-0441 and I-0390; no new risk found, and the eight open risk issues stand.
- Trigger: formula analysis-cadence S-0877
- Items: I-0390, I-0441, I-0444, I-0445
- Seconds: 504
- Cost: 8.3084 USD, estimated

### 2026-12-14T06:18:40Z

- Summary: The stopped background command was the hung first attempt at the thread-timing check (a `grep` left waiting on standard input); I reran it correctly at the time and nothing in the report depends on it. (report design/analysis/2026-12-14-all.md)
- Trigger: formula analysis-cadence S-0959
- Items: I-0470, I-0471, I-0472, I-0473, I-0474, I-0475, I-0476, I-0477, I-0478, I-0479
- Seconds: 975
- Cost: 9.2511 USD, estimated

### 2026-12-21T07:56:59Z

- Summary: Wrote `design/analysis/2026-12-21-all.md` (window 2026-11-21 to 2026-12-21, 53 stories landed in W51, validating lane landed its first nine): filed I-0512 (S-1014, blocked until 2027-01-04, holds one of two in-progress lanes), I-0513 (CLAUDE.md and the strategic-agents convention predate the validating lane, the assistant and the merger) and I-0514 (a role-file or formula change is not held for the operator at acceptance; read, not run), bumped I-0478, I-0479, I-0483, I-0506 and I-0510, and the operator's next step is to answer TH-1527, on which E-0040's eleven drafts wait.
- Trigger: formula analysis-cadence S-1025
- Items: I-0478, I-0479, I-0483, I-0506, I-0510, I-0512, I-0513, I-0514
- Seconds: 503
- Cost: 6.9930 USD, estimated

### 2026-12-30T05:55:54Z

- Summary: Wrote `design/analysis/2026-12-30-all.md` (window 2026-11-30 to 2026-12-30, seven findings, indexed in `design/analysis/README.md`): 49 stories landed in two weeks against 53 the week before, mainly because a refused sub-agent role setting stopped the orchestrator, planner, and curator for four days unseen, seven flai releases failed to publish, and the lane sent 26 stories back; filed I-0586, I-0587, and I-0588 and bumped I-0478, I-0479, I-0513, I-0514, I-0551, and I-0575, all written in S-1068's worktree for that story to commit.
- Trigger: formula analysis-cadence S-1068
- Items: none
- Seconds: 567
- Cost: 8.8697 USD, estimated
