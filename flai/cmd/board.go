package cmd

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// closedKind reports whether a state of kind closes an item: accepted or
// cancelled.
func closedKind(kind string) bool {
	return kind == workflow.KindAccepted || kind == workflow.KindCancelled
}

func newBoardCmd(a *app) *cobra.Command {
	var all bool
	var epic string
	c := &cobra.Command{
		Use:   "board",
		Short: "Print the kanban board",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			items, err := repo.List(true)
			if err != nil {
				return err
			}
			board, err := repo.LoadBoard()
			if err != nil {
				return err
			}
			if epic != "" {
				if epic, err = boardEpic(items, epic); err != nil {
					return err
				}
			}
			base := workitem.NewBoardView(items, board, a.now(), all, release.PendingIDs(a.runner, repo.Root, repo.Manifest, repo), repo.Holds(items))
			if epic != "" {
				base = base.OfEpic(epic)
			}
			view := mergequeue.OnBoard(cmd.Context(), a.runner, repo, base, a.logger())
			columns, counts, breaches := view.Columns, view.Counts, view.Breaches
			if a.jsonOut {
				return a.printJSON(view)
			}
			// the workflow's columns in its order; the merge queue reads under
			// the state its stories await acceptance in (ADR-0301)
			wf := repo.Flow()
			awaiting := workitem.AcceptSource(wf, workitem.Story)
			for _, st := range wf.Names() {
				cards := columns[st]
				// each column names its kind, so the text tells an active
				// column from a waiting one as --json does (I-0404)
				kind := ""
				if k := wf.Kind(st); k != "" {
					kind = " [" + k + "]"
				}
				limit := ""
				if l, ok := board.WIPLimits[st]; ok && l > 0 {
					limit = fmt.Sprintf(" (%d/%d)", counts[st], l)
				}
				fmt.Fprintf(a.out, "%s%s%s\n", st, kind, limit)
				if len(cards) == 0 {
					fmt.Fprintln(a.out, "  -")
				}
				for _, cd := range cards {
					flag := ""
					if cd.Blocked {
						flag = " BLOCKED"
					}
					if cd.Held != nil {
						flag += " HELD"
					}
					fmt.Fprintf(a.out, "  %-6s %-46s %-12s %6s%s\n", cd.ID, truncate(cd.Title, 46), cd.Nature, cd.Age, flag)
					if len(cd.Touches) > 0 {
						fmt.Fprintf(a.out, "         touches %s\n", strings.Join(cd.Touches, ", "))
					}
					if cd.BlockedReason != "" {
						fmt.Fprintf(a.out, "         blocked: %s\n", cd.BlockedReason)
					}
					if cd.Held != nil {
						fmt.Fprintf(a.out, "         %s\n", cd.Held.Reason)
					}
					// an open story's plan; a closed one's is history (S-0176)
					if t := cd.Tasks; t != nil && !closedKind(wf.Kind(st)) {
						fmt.Fprintf(a.out, "         tasks %d ready, %d waiting, %d in progress, %d done; %s\n", t.Ready, t.Waiting, t.InProgress, t.Done, plural(t.Layers, "layer"))
					}
				}
				if line := queueSummary(view.Queue); st == awaiting && line != "" {
					fmt.Fprintf(a.out, "         %s\n", line)
					for _, held := range heldBackLines(view.Queue) {
						fmt.Fprintf(a.out, "         %s\n", held)
					}
				}
			}
			if len(board.Order) > 0 {
				fmt.Fprintf(a.out, "\npull order: %v\n", board.Order)
			}
			// information, not a duty: publishing is the operator's (ADR-0067)
			if len(view.Unpublished) > 0 {
				fmt.Fprintf(a.out, "\naccepted, not yet published: %s (publishing is the operator's: git fetch, then flai release --pending)\n", strings.Join(view.Unpublished, ", "))
			}
			for _, b := range breaches {
				a.logger().Warn("wip limit exceeded", "component", "workitem", "detail", b)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&all, "all", false, "include epics and tasks")
	c.Flags().StringVar(&epic, "epic", "", "show only this epic's card and its stories' and tasks' cards (E-nnnn, any zero padding); counts and WIP limits stay the whole board's")
	c.AddCommand(newBoardLimitCmd(a))
	return c
}

// boardEpic is id, as flai board --epic gives it in any zero padding, as the
// ID of an epic among items, archived ones included; an error says how to
// find one when it names no epic (S-0869).
func boardEpic(items []*workitem.Item, id string) (string, error) {
	canon := workitem.CanonicalID(id)
	for _, it := range items {
		if it.ID != canon {
			continue
		}
		if it.Type != workitem.Epic {
			return "", fmt.Errorf("flai board --epic %s: %s is a %s, not an epic; give an epic's ID, E-nnnn, as flai board --all lists them", id, it.ID, it.Type)
		}
		return it.ID, nil
	}
	return "", fmt.Errorf("flai board --epic %s: no epic has that ID; give an epic's ID, E-nnnn, as flai board --all lists them", id)
}

func newBoardLimitCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "limit <column> <n>",
		Short: "Set a column's WIP limit",
		Long: `Set the WIP limit of a state whose limit is true in the workflow,
design/workflows/board.md or else the baseline, in wip/kanban/board.md, the
one place flai, flai serve, flai check, and the dashboard read it from. On the
baseline those states are ready, in-progress, and review. A state whose limit
is not true is refused. 0 removes the limit. Limits count stories; a move past
one warns.`,
		Example: `  flai board limit in-progress 3
  flai board limit review 0`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("a WIP limit is a whole number, 0 for none; got %q", args[1])
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			// set on the board read inside the board lock (ADR-0306)
			var board *workitem.Board
			if err := repo.UpdateBoard(a.now().Format("2006-01-02"), func(b *workitem.Board, _ []*workitem.Item) error {
				board = b
				return b.SetLimit(args[0], n)
			}); err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]any{"column": args[0], "limit": n, "wip_limits": board.WIPLimits})
			}
			if n == 0 {
				fmt.Fprintf(a.out, "%s: no WIP limit\n", args[0])
			} else {
				fmt.Fprintf(a.out, "%s: WIP limit %d\n", args[0], n)
			}
			return nil
		},
	}
}

// queueSummary is the merge queue on the line under the review column: its
// order and its batch, or that it is off; nothing when it was not read. The
// reasons the others are not eligible are flai queue's to give.
func queueSummary(q *mergequeue.Queue) string {
	switch {
	case q == nil:
		return ""
	case q.Off:
		return "queue off under acceptance.mode " + q.Mode
	}
	order := "none"
	if len(q.Eligible) > 0 {
		ids := make([]string, 0, len(q.Eligible))
		for _, e := range q.Eligible {
			ids = append(ids, e.Story)
		}
		order = strings.Join(ids, ", ")
	}
	batch := "none"
	if q.Batch != nil {
		batch = strings.Join(q.Batch.Stories, ", ") + ", step " + q.Batch.Step
	}
	return "queue: " + order + "; batch: " + batch + preflightSummary(q.Preflight)
}

// preflightSummary is the preflight's hold on the queue line (ADR-0234): the
// files its findings name, each once in their order, and its thread once
// flai serve has opened it; "" while it does not hold the queue.
func preflightSummary(p *mergequeue.PreflightHold) string {
	if p == nil {
		return ""
	}
	var files []string
	for _, f := range p.Findings {
		if name := cmp.Or(f.Path, f.Tier); !slices.Contains(files, name) {
			files = append(files, name)
		}
	}
	line := "; held by the preflight on " + strings.Join(files, ", ")
	if p.Thread != "" {
		line += ", thread " + p.Thread
	}
	return line
}

// heldBackLines are the stories in review the main checkout's uncommitted
// files hold back, one line each with the files and the command that frees
// it, until they are clean (ADR-0178).
func heldBackLines(q *mergequeue.Queue) []string {
	if q == nil {
		return nil
	}
	var lines []string
	for _, e := range q.Ineligible {
		for _, r := range e.Reasons {
			if r.Kind == mergequeue.KindDirtyMain {
				lines = append(lines, fmt.Sprintf("held back: %s by the main checkout's uncommitted %s; free it: %s", e.Story, strings.Join(r.Paths, ", "), r.Command))
			}
		}
	}
	return lines
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// mainRootOf is the main checkout, where acceptances are committed.
func mainRootOf(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

func tagsNote(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return ", tags " + strings.Join(tags, ", ")
}
