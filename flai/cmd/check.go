package cmd

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func newCheckCmd(a *app) *cobra.Command {
	var strict, record, fix bool
	var stories []string
	c := &cobra.Command{
		Use:   "check [dir]",
		Short: "Validate the repository against the system-flow standard",
		Long: `Check the manifest, layout, every work item in kanban and archive, the
narratives and their index, the board, and documentation front matter.

Findings print as path:line: level: rule: message. Errors exit 1; with
--strict warnings do too, except seven that only the operator clears: the
review column over its limit, which acceptance clears, an epic behind its
stories (epic.lags-stories), which moving or accepting the epic clears,
a built-in role file the project lacks (roles.baseline), whose baseline
flai runs in its place and which flai upgrade clears by adding the file, and
a host-wide checks list the host's configuration still holds
(checks.host-wide, read from FLAI_CONFIG, else ~/.flai/config.json, never
written), which refuses every checks run on the host until flai serve checks
move or flai serve checks clear --host-wide removes it (ADR-0341), and a
retired provider (ADR-0369): an entry of the host configuration's
agent.providers (host.providers, read from the same file), the manifest's
providers (manifest.providers), or an agent, the manifest's or an open
story's, that names a provider (manifest.provider, item.agent-provider),
each naming the flai serve agent harness command that sets its values on a
harness, which carries its own provider now, and an option of an agent, the
manifest's or an open story's, that its harness refuses, so that no agent
starts with it (agent.refused, ADR-0417), each naming how to remove it, and
an orchestration.permissions.confirm_after set while the delegate host action
is on for the project (host.confirm-after, read from the same file), since
flai serve then confirms nothing by timeout (ADR-0433). --strict passes over a
decision of the delegate's that breaks a rule for its summary too
(threads.decision-summary), which nobody clears, since an entry on a thread is
not rewritten.

A front-matter field this flai does not know is an error, since it may be
misspelled. On a work item it is a warning --strict passes over instead
(item.unknown-field, ADR-0424) when the project's own flai knows the field,
main's or that of the branch of the item's own story, as the flai
sub-project's internal/workitem/front-matter-fields.txt names it there; when
the clone has no branch of the story to tell and the story is in progress or
waiting, as in CI; and when the story is cancelled. So a story that adds a
field can use it on its own item once its branch names it.

With --story S-nnnn, a finding is inside the story when it is on the
story's item file or one of its tasks', its narrative, a thread anchored on
the story or one of its tasks, or a path its branch changes against the main
branch (as flai stream diff reads it), or that is uncommitted in its
worktree. Every other finding is outside it. A wip.overlap that names the
story is outside it too, and one between two other stories is left out, as
is an item.archive outside the story, which only flai archive in the main
checkout clears, a board.wip-limit outside the story, which counts the main
checkout's columns and only the operator's acceptances, cancellations, or a
raised limit clear, a board.wip-state outside a story that does not change the
workflow file, a limit in the main checkout's board on a state that takes
none, an issues.no-story outside the story, which names an
issue the story did not touch and only the operator's choice to make a story
for it clears, a threads.archived outside the story, an open or answered
thread on an archived item that only the operator or the thread's opener
resolves in the main checkout, a threads.decision-summary outside the story, on
an entry nobody rewrites, a narrative.missing outside the story, a
story in progress or in review with no narrative, which only that story's
agent or the operator opens with flai stream open, an item.blocked-closed
outside the story, a done or cancelled item with a blocked interval left
open at its close, which only flai unblock on that item in the main
checkout closes, a story.unaccepted outside the story, another done story
never archived or with its branch left unmerged, which only flai accept or
the operator's merge or deletion of the branch in the main checkout clears,
the note components.examples gives when it could not check examples for
want of node or a sub-project's svelte, unless the story changes a file
under the folder it names, which only installing the tool clears, the
agent.image findings that the project's image layer
went unchecked for want of docker or is not built, unless the story changes
system-flow.yaml or the layer's Dockerfile, which only the host's Docker and
its built image clear, a checks.host-wide, a host-wide checks list the host's
configuration still holds, unless the story changes system-flow.yaml, which
only the operator's flai serve checks move or clear --host-wide clears, a
host.providers, a retired provider the host's configuration still holds,
unless the story changes system-flow.yaml, which only the operator's removal
of it clears, a host.confirm-after unless the story changes system-flow.yaml,
an agent.refused on another story's agent, or on the manifest's
unless the story changes system-flow.yaml, an item.unknown-field that --strict
passes over on another story's item, which that story's landing or a newer
flai clears, and a markdown or narrative.state finding on the
narrative of another story that is neither done nor cancelled, which that
story's own close-out finds. A finding outside keeps its level and is printed with
"(outside S-nnnn)"; it is a note that neither an error nor --strict fails
on, and the summary counts it, as does outside in --json. Without --story
every finding counts, as the main branch's check needs.

--story takes several stories, comma-separated or repeated, as a merge
queue batch names the stories it verifies: a finding is inside when it is
inside any of them, and outside only when it is outside every one, printed
with "(outside S-0001, S-0002)". A wip.overlap is outside when it names any
of them and left out when it names none, and a markdown or narrative.state
finding is left out on the narrative of an open story that is none of them.

With --record-issues and one story, each rule with findings outside the
story is recorded in design/issues, in the checkout the run reads, which is
the story's worktree at close-out. A wip.overlap is not recorded: the pull
hold and the other story's agent clear it. Nor is what the scoped check
leaves out, such as a narrative.missing on another story. Each rule is recorded in the open
issue whose title names it, as "flai check finds ` + "`story.unaccepted`" + ` outside
the story at close-out" does, opened with class efficiency when none is,
with an instance naming the story and each finding's path and message. An
instance for the same story and the same findings is written once, so
running the check again does not count it again; another story, or other
findings, bump the count.
summary.md is regenerated, each issue is printed as opened, bumped, or
already recorded, and --json lists them in recorded. The run records
whether or not it passes; a failure to record is an error. With several
stories --record-issues is refused: it records a close-out's findings, and a
batch records none.

With --fix, each rule on a generated file that the run reports inside it
has the file rewritten from its sources, as the command that generates it
does: issues.summary rewrites design/issues/summary.md, as flai issue
summary does, and adr.index rewrites design/adrs/README.md, as flai adr
index does (ADR-0228). A hand-written file is never rewritten. The check then runs
again; each file rewritten is printed as "rewrote <path> (<rule>)", or
"rewrote nothing" when no finding had a fixer, before what remains, and
--json lists them in fixed.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if record && len(stories) == 0 {
				return fmt.Errorf("--record-issues records the findings outside a story: give --story S-nnnn")
			}
			if record && len(stories) > 1 {
				return fmt.Errorf("--record-issues records the findings outside one story's close-out, and --story names %d (%s): give --story one story, or run without --record-issues, as a merge queue batch does", len(stories), strings.Join(stories, ", "))
			}
			var repo *workitem.Repo
			var err error
			if len(args) == 1 {
				repo, err = workitem.OpenUnchecked(args[0])
			} else {
				repo, err = a.projectUnchecked()
			}
			if err != nil {
				return err
			}
			if repo.MainAbsent != "" {
				// the board is the main checkout's wip/, not the worktree's
				// tracked copy (I-0219); check has no MCP tool of its own
				return fmt.Errorf("flai check needs the main checkout %s, whose wip/ is the board, which is not here: %s is a story worktree mounted without it, as in an agent container; run flai check on the host, or call the MCP tool verify, which runs it there", repo.MainAbsent, repo.Root)
			}
			ids := make([]string, 0, len(stories))
			for _, story := range stories {
				it, err := repo.Get(story)
				if err != nil {
					return err
				}
				ids = append(ids, it.ID)
			}
			scope := strings.Join(ids, ", ")
			res, err := check.RunScoped(repo, a.runner, a.now(), ids...)
			if err != nil {
				return err
			}
			var fixed []check.Fixed
			if fix {
				if fixed, err = check.Fix(repo, res, a.now()); err != nil {
					return err
				}
				if res, err = check.RunScoped(repo, a.runner, a.now(), ids...); err != nil {
					return err
				}
			}
			var recorded []recordedIssue
			if record {
				if recorded, err = a.recordOutside(repo, res, ids[0]); err != nil {
					return err
				}
			}
			if a.jsonOut {
				var v any = res
				switch {
				case record:
					v = checkRecorded{Result: res, Recorded: recorded, Fixed: fixed}
				case fix:
					v = checkFixed{Result: res, Fixed: fixed}
				}
				if err := a.printJSON(v); err != nil {
					return err
				}
			} else {
				if fix && len(fixed) == 0 {
					fmt.Fprintln(a.out, "rewrote nothing")
				}
				for _, f := range fixed {
					fmt.Fprintf(a.out, "rewrote %s (%s)\n", f.Path, f.Rule)
				}
				for _, f := range res.Findings {
					fmt.Fprintf(a.out, "%s:%d: %s: %s: %s", f.Path, f.Line, f.Level, f.Rule, f.Message)
					if f.Outside {
						fmt.Fprintf(a.out, " (outside %s)", scope)
					}
					fmt.Fprintln(a.out)
				}
				fmt.Fprintf(a.out, "%d items checked, %d errors, %d warnings", res.Items, res.Errors, res.Warnings)
				if res.Advisory > 0 {
					// S-0243: say which warnings --strict does not fail on.
					fmt.Fprintf(a.out, " (%d that --strict passes over: review over its limit, an epic behind its stories, and a built-in role file the project lacks, which only the operator clears, or a narrative not yet written, which flai stream state writes, or component examples left unchecked for want of node, a Svelte sub-project, or a sub-project's svelte, or the project's image layer not built or left unchecked for want of docker, which only building it clears, or a host-wide checks list the host configuration still holds, which only the operator moves or clears, or a retired provider the host configuration, the manifest, or an open story still names, which only moving its values to a harness clears (ADR-0369), or a story in progress keeping a folder touch or a story three or more open stories name in after, which only their stories clear, or two stories in progress whose claims overlap, which the trial merge judged (ADR-0230), or a work item's field that this flai does not know and the project's own does, which its story's landing or a newer flai clears (ADR-0424))", res.Advisory)
				}
				if res.Outside > 0 {
					// S-0249: say how many findings were notes outside the story.
					fmt.Fprintf(a.out, "; %d outside %s, notes the run passes over", res.Outside, scope)
				}
				fmt.Fprintln(a.out)
				for _, r := range recorded {
					fmt.Fprintf(a.out, "recorded %s outside %s in %s (%s)\n", r.Rule, scope, r.Issue, r.describe())
				}
			}
			if !res.OK(strict) {
				return &exitError{code: 1}
			}
			return nil
		},
	}
	c.Flags().BoolVar(&strict, "strict", false, "treat warnings as failures, except the review column over its limit and an epic behind its stories")
	c.Flags().StringSliceVar(&stories, "story", nil, "scope the run to a story (S-nnnn), or to several, comma-separated or repeated: findings outside every one are notes that do not fail it")
	c.Flags().BoolVar(&fix, "fix", false, "rewrite the generated files the run reports from their sources, then check again")
	c.Flags().BoolVar(&record, "record-issues", false, "with --story and one story, record each rule's findings outside the story in an issue, opening or bumping it once per story and findings")
	return c
}

// checkRecorded is flai check --json with --record-issues: the result, and
// the issues the findings outside the story were recorded in, and with --fix
// the files rewritten.
type checkRecorded struct {
	*check.Result
	Recorded []recordedIssue `json:"recorded"`
	Fixed    []check.Fixed   `json:"fixed,omitempty"`
}

// checkFixed is flai check --json with --fix: the result of the run after
// fixing, and the files rewritten.
type checkFixed struct {
	*check.Result
	Fixed []check.Fixed `json:"fixed"`
}

// recordedIssue is the issue one rule's findings outside a story were
// recorded in, and what recording them did.
type recordedIssue struct {
	Rule    string         `json:"rule"`
	Issue   string         `json:"issue"`
	Path    string         `json:"path"`
	Outcome issues.Outcome `json:"outcome"`
	Count   int            `json:"count"`
}

func (r recordedIssue) describe() string {
	if r.Outcome == issues.Opened {
		return string(r.Outcome)
	}
	return fmt.Sprintf("%s, count %d", r.Outcome, r.Count)
}

// recordOutside records each rule's findings outside story in its open issue
// (issues.RecordOnce), in rule order, and regenerates summary.md when one was
// opened or bumped. A wip.overlap is never recorded (ADR-0115 §3): the pull
// hold, the overlapped change, the report on a growing claim, and the trial
// merge report it where it can be acted on, and an issue would only count
// how often stories ran side by side (I-0076). An item.archive outside the
// story never reaches it: the scoped check leaves it out (ADR-0122), as it
// does a board.wip-limit (ADR-0133), a board.wip-state (ADR-0301 §6), an
// issues.no-story (ADR-0136), a threads.archived (ADR-0137), a
// threads.decision-summary (ADR-0433 § 11), a
// narrative.missing on another story with no
// narrative (ADR-0256), an item.blocked-closed on another item (ADR-0296),
// a story.unaccepted on another story (ADR-0299), the components.examples
// note for examples left unchecked for want of node or a sub-project's
// svelte (ADR-0171), and the agent.image findings that the image layer went
// unchecked for want of docker or is not built (ADR-0255), outside the
// story, and a markdown or narrative.state finding on another open story's narrative (ADR-0123,
// ADR-0125), and an item.unknown-field on another story's item whose field
// the project's own flai knows (ADR-0424). A finding on an active work item is recorded only when it still
// holds under the checked-write lock (confirmItemFindings, I-0316).
func (a *app) recordOutside(repo *workitem.Repo, res *check.Result, story string) ([]recordedIssue, error) {
	byRule := map[string][]string{}
	for _, f := range a.confirmItemFindings(repo, res.Findings, story) {
		if !f.Outside || f.Rule == "wip.overlap" {
			continue
		}
		line := findingText(f.Message)
		if f.Path != "" {
			line = "`" + projectPath(repo, f.Path) + "`: " + line
		}
		if !slices.Contains(byRule[f.Rule], line) {
			byRule[f.Rule] = append(byRule[f.Rule], line)
		}
	}
	rules := slices.Sorted(maps.Keys(byRule))
	out := make([]recordedIssue, 0, len(rules))
	changed := false
	for _, rule := range rules {
		lines := byRule[rule]
		slices.Sort(lines)
		is, outcome, err := issues.RecordOnce(repo, issues.NewOptions{
			Title: fmt.Sprintf("flai check finds `%s` outside the story at close-out", rule),
			Class: "efficiency", Story: story, Now: a.now(), Runner: a.runner,
			Note: "flai check found outside the story:\n" + strings.Join(lines, "\n"),
		})
		if err != nil {
			return nil, fmt.Errorf("record the %s findings outside %s as an issue: %w; fix the issue file or run without --record-issues", rule, story, err)
		}
		changed = changed || outcome != issues.Already
		out = append(out, recordedIssue{Rule: rule, Issue: is.ID, Path: relPath(repo.Root, is.Path), Outcome: outcome, Count: is.Count})
	}
	if changed {
		if _, err := issues.WriteSummary(repo, a.now()); err != nil {
			return nil, fmt.Errorf("regenerate %s after recording the findings outside %s: %w", issues.SummaryFile, story, err)
		}
	}
	return out, nil
}

// confirmItemFindings is findings less each one outside story, on an active
// work item's file, that no longer holds once the checked writes in flight
// have kept or undone what they wrote (I-0316). A checked creation or edit
// writes the item, checks it, and removes or restores it when the check
// refuses it, all under the checked-write lock (ADR-0272, ADR-0275); a check
// run without that lock can read the item between the write and its removal
// and report what never stays. So, under the lock, it runs the checked
// write's rules on those items again (check.RunItemWrite) and keeps a
// finding only when the run still gives one of its rule on its file. It warns
// how many it passed over. When the lock cannot be taken or the run fails, it
// warns and keeps every finding, so a close-out never stops on it.
func (a *app) confirmItemFindings(repo *workitem.Repo, findings []check.Finding, story string) []check.Finding {
	var dirs []string
	for _, typ := range []string{workitem.Epic, workitem.Story, workitem.Task} {
		dirs = append(dirs, repo.ItemDir(typ, false))
	}
	abs := func(p string) string {
		if !filepath.IsAbs(p) {
			p = filepath.Join(repo.Root, p)
		}
		return filepath.Clean(p)
	}
	onItem := func(f check.Finding) bool {
		if !f.Outside || f.Rule == "wip.overlap" || f.Path == "" {
			return false
		}
		p := abs(f.Path)
		for _, d := range dirs {
			if filepath.Dir(p) == filepath.Clean(d) {
				return true
			}
		}
		return false
	}
	var paths []string
	for _, f := range findings {
		if onItem(f) && !slices.Contains(paths, abs(f.Path)) {
			paths = append(paths, abs(f.Path))
		}
	}
	if len(paths) == 0 {
		return findings
	}
	log := a.logger().With("component", "cmd", "story", story)
	unlock, err := repo.LockCheckedWrites()
	if err != nil {
		log.Warn("findings on work items recorded unconfirmed", "count", len(paths), "err", err.Error())
		return findings
	}
	defer unlock()
	// a snapshot of the items kept from before a removal is not fresh
	workitem.ItemsChanged(repo.KanbanDir())
	again, err := check.RunItemWrite(repo, a.now(), check.Write{Paths: paths})
	if err != nil {
		log.Warn("findings on work items recorded unconfirmed", "count", len(paths), "err", err.Error())
		return findings
	}
	holds := map[string]bool{}
	for _, f := range again.Findings {
		if f.Path != "" {
			holds[f.Rule+"\x00"+abs(f.Path)] = true
		}
	}
	kept := make([]check.Finding, 0, len(findings))
	var passed []string
	for _, f := range findings {
		if onItem(f) && !holds[f.Rule+"\x00"+abs(f.Path)] {
			passed = append(passed, f.Rule+" "+projectPath(repo, f.Path))
			continue
		}
		kept = append(kept, f)
	}
	if len(passed) > 0 {
		log.Warn("findings outside the story passed over, gone once checked writes finished", "count", len(passed), "findings", strings.Join(passed, "; "))
	}
	return kept
}

// findingText is a finding's message as one line of an issue's markdown, in a
// code span: its whitespace collapsed, and its backticks made quotes, since
// they would end the span. A message may quote another file's text, such as a
// bare URL or a loose asterisk, and outside a code span the markdown lint
// would refuse the issue, which would stop the close-out that records it
// (S-1107).
func findingText(message string) string {
	return "`" + strings.ReplaceAll(strings.Join(strings.Fields(message), " "), "`", "'") + "`"
}

// projectPath is p as the project names it, from its main checkout where
// it has one: run in a story's worktree, the findings on wip/, which lives in
// the main checkout, are named from the worktree with ../ (S-0249).
func projectPath(repo *workitem.Repo, p string) string {
	abs := p
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(repo.Root, p)
	}
	for _, root := range []string{repo.Root, repo.MainRoot} {
		if root == "" {
			continue
		}
		if rel, err := filepath.Rel(root, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(p)
}

// exitError signals a non-zero exit, with an optional message the boundary
// logs as the fatal event.
type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }
