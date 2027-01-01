package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai criteria lists, ticks, and unticks a story's acceptance criteria
// (S-0282), and records which the operator waives (S-0969).
func newCriteriaCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "criteria",
		Short: "List, tick, and waive an item's acceptance criteria by their numbers",
		Long: `An item's acceptance criteria are the checkboxes under its
## Acceptance criteria heading, numbered from 1 in the order they appear, as
flai criteria list prints them. An agent ticks a criterion once it has
verified it, and not before (work-management.md); flai criteria tick changes
that one box and every other byte of the body stays as it was.

An agent's tick carries evidence (ADR-0404): --commit, the commit that meets
the criterion, --file, each changed file that meets it, and --test, the test
or check that shows it, given to every criterion the command names. flai
resolves the commit to its full hash in the story's worktree and refuses one
its git does not know, and keeps the evidence in the story's front matter.
A session flai serve started, or one with FLAI_ROLE or FLAI_STORY set, is an
agent's, as flai move judges it, and its tick without all three is refused.
The operator's tick needs none, but evidence given is kept. Ticking a ticked
criterion again with evidence replaces its evidence, which is how an agent
records it again at the branch's head after the close-out's sync.

A formula's instance, a story with formula:, gives --task in place of the
three: the task of the criterion's step, done or cancelled (ADR-0404 §5),
since its branch may change no file. flai refuses --task on any other story,
and a task that is not the story's or not done or cancelled. untick
takes none, and unticking a criterion drops its evidence. list prints each
ticked criterion's evidence below it.

tick and untick are an edit of the body, made as flai edit makes one: an
archived or closed item is refused (exit 4), as is a finding the change
introduces inside the story, as flai edit says; with --hash, a change
someone made meanwhile is a conflict (exit 3); and agents connected over MCP are told the criteria changed. A
number there is not is refused, and nothing is written.

The MCP tool criteria_tick and the dashboard tick and untick criteria the
same way.

A story goes to review, and is accepted, only with every criterion ticked or
waived, by the operator or by the delegate for them (ADR-0379, ADR-0406,
ADR-0433). waive records that approval in
the story's waivers, with its reason, who gave it, and when, and ticks
nothing: the box stays unticked, in the archive too, and a tick still says the
criterion was verified. unwaive ends it, and so does rewording the criterion,
and the story is then held again. Both are the operator's: they refuse every
session flai serve started, as flai guard does. The delegate waives with flai
thread decide --waive instead, on a thread that asks for the waiver.`,
		Example: `  flai criteria list S-0282
  flai criteria tick S-0282 1 3
  flai criteria tick S-0282 1,3 --commit HEAD --file flai/cmd/criteria.go --test "TestCriteriaList" --autocommit
  flai criteria tick S-0585 2 --task T-2001
  flai criteria untick S-0282 2
  flai criteria waive S-0282 3 --reason "only the real cluster shows it"
  flai criteria unwaive S-0282 3
  flai criteria list S-0282 --json`,
	}
	c.AddCommand(newCriteriaListCmd(a), newCriteriaTickCmd(a, true), newCriteriaTickCmd(a, false), newCriteriaWaiveCmd(a, true), newCriteriaWaiveCmd(a, false))
	return c
}

// newCriteriaListCmd prints an item's acceptance criteria; it reads, so an
// archived item is listed too.
func newCriteriaListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list <id>",
		Short: "Print an item's acceptance criteria, numbered, which are ticked and with what evidence, and which are waived",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			v, err := itemedit.Show(repo, args[0])
			if err != nil {
				return err
			}
			list := itemedit.CriteriaOf(v.Body, v.Waivers, v.Evidence)
			if a.jsonOut {
				return a.printJSON(map[string]any{"id": v.ID, "path": v.Path, "hash": v.Hash, "criteria": list})
			}
			printCriteria(a.out, v.ID, list)
			return nil
		},
	}
}

// newCriteriaTickCmd is flai criteria tick, or untick when tick is false.
func newCriteriaTickCmd(a *app, tick bool) *cobra.Command {
	verb := "tick"
	if !tick {
		verb = "untick"
	}
	var f criteriaFlags
	var ev tickEvidenceFlags
	c := &cobra.Command{
		Use:   verb + " <id> <n>...",
		Short: strings.ToUpper(verb[:1]) + verb[1:] + " an item's acceptance criteria by the numbers flai criteria list prints",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, err := criterionNumbers(args[1:])
			if err != nil {
				return err
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			v, err := itemedit.Show(repo, args[0])
			if err != nil {
				return err
			}
			if !v.Editable {
				r := &docedit.RefusedError{Path: v.Path, Reason: v.Reason}
				if a.jsonOut {
					_ = a.printJSON(map[string]any{"refused": r})
				}
				return &exitError{code: exitDocRefused, msg: r.Error()}
			}
			var body string
			if tick {
				body, err = itemedit.Tick(v.Body, ns, nil)
			} else {
				body, err = itemedit.Tick(v.Body, nil, ns)
			}
			var inv *itemedit.InvalidError
			if errors.As(err, &inv) {
				return fmt.Errorf("rule: %s", inv.Error())
			}
			if err != nil {
				return err
			}
			ch := itemedit.Change{Body: &body}
			if tick {
				entries, err := ev.entries(ns)
				if err != nil {
					return err
				}
				// checked, and its commits resolved, before anything is written
				ch.Evidence, err = itemedit.TickEvidence(repo, a.runner, v.ID, body, entries)
				if errors.As(err, &inv) {
					return fmt.Errorf("rule: %s", inv.Error())
				}
				if err != nil {
					return err
				}
				if err := taskEvidence(repo, v.ID, entries); err != nil {
					return err
				}
			}
			before := itemedit.Criteria(v.Body)
			after := itemedit.Criteria(body)
			var moved []string
			for i := range after {
				if after[i].Ticked != before[i].Ticked {
					moved = append(moved, strconv.Itoa(after[i].N))
				}
			}
			message := fmt.Sprintf("%s criteria %s", verb, strings.Join(moved, ", "))
			done := verb + "ed " + strings.Join(moved, ", ")
			if ch.Evidence != nil {
				which := strings.Join(numbers(ns), ", ")
				message, done = "tick criteria "+which+" with evidence", "ticked "+which+" with evidence"
			}
			return a.writeCriteria(repo, v, ch, f, message, done)
		},
	}
	if tick {
		ev.add(c)
	}
	f.add(c, "ticks")
	return c
}

// tickEvidenceFlags are flai criteria tick's evidence (S-1064, ADR-0404),
// given to every criterion it names.
type tickEvidenceFlags struct {
	commit, test, task string
	files              []string
}

func (e *tickEvidenceFlags) add(c *cobra.Command) {
	fs := c.Flags()
	fs.StringVar(&e.commit, "commit", "", "the commit that meets the criteria, on the story's branch: a hash or a revision such as HEAD, kept as its full hash (an agent's tick needs it)")
	fs.StringArrayVar(&e.files, "file", nil, "a changed file that meets the criteria, as a path from the repository root (repeatable; an agent's tick needs one)")
	fs.StringVar(&e.test, "test", "", "the test or check that shows the criteria met, one line (an agent's tick needs it)")
	fs.StringVar(&e.task, "task", "", "for a formula's instance alone: the task of the criteria's step, done or cancelled, in place of --commit, --file, and --test")
}

// entries is the evidence of each criterion in ns, none when no flag is
// given; an agent's tick without all three flags is refused, naming them,
// and the operator's needs none.
func (e *tickEvidenceFlags) entries(ns []int) (map[int]workitem.Evidence, error) {
	given := e.commit != "" || len(e.files) > 0 || e.test != "" || e.task != ""
	complete := strings.TrimSpace(e.task) != "" || strings.TrimSpace(e.commit) != "" && len(e.files) > 0 && strings.TrimSpace(e.test) != ""
	if !complete && mover() != workflow.MoverOperator {
		which := "criterion " + strings.Join(numbers(ns), ", ")
		if len(ns) > 1 {
			which = "criteria " + strings.Join(numbers(ns), ", ")
		}
		return nil, fmt.Errorf("rule: an agent's tick needs its evidence, and the tick of %s lacks it: give --commit <rev>, the commit that meets it, --file <path> for each changed file that meets it, and --test \"<what>\", the test or check that shows it, or for a formula's instance --task <T-nnnn>, the step's task (ADR-0404)", which)
	}
	if !given {
		return nil, nil
	}
	out := make(map[int]workitem.Evidence, len(ns))
	for _, n := range ns {
		ev := workitem.Evidence{Commit: e.commit, Files: slices.Clone(e.files), Test: e.test}
		if strings.TrimSpace(e.task) != "" {
			ev.Task = workitem.CanonicalID(e.task)
		}
		out[n] = ev
	}
	return out, nil
}

// taskEvidence refuses the entries naming a task that is not one of story's
// or is not done or cancelled (ADR-0404 §5), reading the items only when an
// entry names one.
func taskEvidence(repo *workitem.Repo, story string, entries map[int]workitem.Evidence) error {
	if !workitem.NamesTask(entries) {
		return nil
	}
	all, err := repo.List(false)
	if err != nil {
		return err
	}
	if why := workitem.TaskEvidenceRefusal(repo.Flow(), all, story, entries); why != "" {
		return fmt.Errorf("rule: %s", why)
	}
	return nil
}

// numbers are ns as words.
func numbers(ns []int) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = strconv.Itoa(n)
	}
	return out
}

// newCriteriaWaiveCmd is flai criteria waive, or unwaive when waive is false
// (S-0969, ADR-0379).
func newCriteriaWaiveCmd(a *app, waive bool) *cobra.Command {
	verb, short := "waive", "Let a story go to review and be accepted with the named acceptance criteria unticked (the operator's)"
	if !waive {
		verb, short = "unwaive", "End the waivers of the named acceptance criteria (the operator's)"
	}
	var f criteriaFlags
	var reason string
	c := &cobra.Command{
		Use:   verb + " <story> <n>...",
		Short: short,
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := operatorWaives(verb); err != nil {
				return err
			}
			ns, err := criterionNumbers(args[1:])
			if err != nil {
				return err
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			v, err := itemedit.Show(repo, args[0])
			if err != nil {
				return err
			}
			edit := itemedit.WaiversEdit{Waive: ns, Reason: reason}
			if !waive {
				edit = itemedit.WaiversEdit{Unwaive: ns}
			}
			words := make([]string, len(ns))
			for i, n := range ns {
				words[i] = strconv.Itoa(n)
			}
			which := strings.Join(words, ", ")
			return a.writeCriteria(repo, v, itemedit.Change{Waivers: &edit}, f, verb+" criteria "+which, verb+"d "+which)
		},
	}
	if waive {
		c.Flags().StringVar(&reason, "reason", "", "why the story may go to review and be accepted with the criterion unticked, one line (required)")
	}
	f.add(c, verb+"s")
	return c
}

// operatorWaives refuses verb, waive or unwaive, to a session flai serve
// started, the orchestrator's included: a waiver is the operator's approval
// (ADR-0379). flai guard refuses it too, and this holds where the harness
// runs no guard. The delegate is told of its own way to waive.
func operatorWaives(verb string) error {
	if mover() == workflow.MoverOperator {
		return nil
	}
	if os.Getenv("FLAI_ROLE") == guard.RoleDecide {
		return fmt.Errorf("rule: flai criteria %s is the operator's: the delegate waives a criterion only on a thread that asks for it, with flai thread decide <thread> --waive <n> (the MCP tool thread_decide with waive), and ends no waiver (ADR-0433)", verb)
	}
	return fmt.Errorf("rule: flai criteria %s is the operator's: no session flai serve started gives or ends a waiver (ADR-0379); ask for it on a thread on the story that names each criterion (ask_waiver of the MCP tool thread_open, or flai thread new --ask-waiver) and says why it cannot be verified", verb)
}

// criteriaFlags are the flags of each flai criteria command that writes.
type criteriaFlags struct {
	hash, by   string
	trailers   []string
	autocommit bool
}

// add gives c the flags; does is what the command does, such as ticks.
func (f *criteriaFlags) add(c *cobra.Command, does string) {
	fs := c.Flags()
	fs.StringVar(&f.hash, "hash", "", "the hash flai criteria list --json or flai edit --show printed; a change made meanwhile is then a conflict")
	fs.StringVar(&f.by, "by", "", "who "+does+", as agents are told (default: FLAI_AGENT, then the config author)")
	fs.BoolVar(&f.autocommit, "autocommit", false, "commit the item, unless dashboard.autocommit is false")
	fs.StringArrayVar(&f.trailers, "trailer", nil, "trailer line for the commit (repeatable)")
}

// writeCriteria makes ch on the item v shows and prints its criteria after it.
// message is the commit's subject, and done what a person is told changed.
func (a *app) writeCriteria(repo *workitem.Repo, v *itemedit.View, ch itemedit.Change, f criteriaFlags, message, done string) error {
	by := cmp.Or(f.by, a.writer())
	res, err := itemedit.Apply(repo, a.runner, v.ID, ch, itemedit.Options{Hash: cmp.Or(f.hash, v.Hash), By: by, Message: message, Trailers: f.trailers, NoCommit: !f.autocommit, Now: a.now()})
	if c, ok := docedit.IsConflict(err); ok {
		if a.jsonOut {
			_ = a.printJSON(map[string]any{"conflict": c})
		}
		return &exitError{code: exitDocConflict, msg: c.Error()}
	}
	if r, ok := docedit.IsRefused(err); ok {
		if a.jsonOut {
			_ = a.printJSON(map[string]any{"refused": r})
		} else {
			for _, fd := range r.Findings {
				fmt.Fprintf(a.out, "%s:%d: %s: %s: %s\n", fd.Path, fd.Line, fd.Level, fd.Rule, fd.Message)
			}
		}
		return &exitError{code: exitDocRefused, msg: r.Error()}
	}
	var inv *itemedit.InvalidError
	if errors.As(err, &inv) {
		return fmt.Errorf("rule: %s", inv.Error())
	}
	if err != nil {
		return err
	}
	now, err := itemedit.Show(repo, res.ID)
	if err != nil {
		return err
	}
	list := itemedit.CriteriaOf(now.Body, now.Waivers, now.Evidence)
	if a.jsonOut {
		return a.printJSON(struct {
			*itemedit.Result
			Criteria []itemedit.Criterion `json:"criteria"`
		}{res, list})
	}
	if res.Unchanged {
		fmt.Fprintf(a.out, "%s: unchanged\n", res.ID)
	} else {
		fmt.Fprintf(a.out, "%s: %s\n", res.ID, done)
	}
	switch {
	case res.Committed:
		fmt.Fprintf(a.out, "  committed %s (%d file(s))\n", res.Commit, len(res.Files))
	case res.CommitError != "":
		fmt.Fprintf(a.out, "  changed, not committed: %s\n", res.CommitError)
	}
	printCriteria(a.out, res.ID, list)
	return nil
}

// criterionNumbers reads the numbers of criteria from words, each one number
// or several separated by commas.
func criterionNumbers(words []string) ([]int, error) {
	var out []int
	seen := map[int]bool{}
	for _, w := range words {
		for _, part := range strings.Split(w, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			n, err := strconv.Atoi(part)
			if err != nil || n < 1 {
				return nil, fmt.Errorf("rule: %q is not the number of an acceptance criterion: give the numbers flai criteria list prints, such as 1 3 or 1,3", part)
			}
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	return out, nil
}

// printCriteria prints id's criteria under a line that counts the ticked,
// each one the operator waived, ticked since or not, with who waived it and
// why, and each ticked one with evidence with what showed it met.
func printCriteria(w io.Writer, id string, list []itemedit.Criterion) {
	ticked := 0
	for _, c := range list {
		if c.Ticked {
			ticked++
		}
	}
	fmt.Fprintf(w, "%s: %d of %d ticked\n", id, ticked, len(list))
	for _, c := range list {
		mark := " "
		if c.Ticked {
			mark = "x"
		}
		fmt.Fprintf(w, "  %d [%s] %s\n", c.N, mark, c.Text)
		if c.Waived != nil {
			fmt.Fprintf(w, "      %s\n", itemedit.WaivedBy(*c.Waived))
		}
		if c.Evidence != nil {
			fmt.Fprintf(w, "      %s\n", itemedit.EvidencedBy(*c.Evidence))
		}
	}
}
