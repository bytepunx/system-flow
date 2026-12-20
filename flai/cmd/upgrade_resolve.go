package cmd

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

func newUpgradeResolveCmd(a *app) *cobra.Command {
	var note string
	var open bool
	c := &cobra.Command{
		Use:   "resolve <path> <block> --note <text> [--open]",
		Short: "Record how a block of a template upgrade's file was settled, with a note",
		Long: `Record the decision on one block of a file in the open template upgrade
session, per ADR-0398 §4 and §5: the merger runs it for each block it settles
in the upgrade's worktree. A block is named by its file, from the project's
root, and its number among the file's blocks as flai upgrade start left the
file, as flai upgrade status <path> lists them; those numbers never change
during a session, however the worktree's file is rewritten.

Without --open the block's decision is merged, and --note says how it was
settled. With --open the block stays open for the operator, and --note says
why it was left to them. Resolving a block again replaces its decision. The
decision records the block's hash, so a decision whose block no longer
matches is reported by flai upgrade status <path> and applied to no block.

It refuses, writing nothing, with no session open, a path the session does
not hold, a block number the file does not have, and an empty note. It works
on the main checkout, from wherever in the repository it runs. It prints the
block and its decision; --json prints the decision recorded.`,
		Example: `  flai upgrade resolve CLAUDE.md 1 --note "kept the project's build line over the template's"
  flai upgrade resolve Makefile 2 --open --note "the project and the template name the test target differently"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("resolve block %q of %s in the template upgrade: the block is not a number from 1; give its number as flai upgrade status %s lists it", args[1], args[0], args[0])
			}
			root, err := a.sessionRoot("flai upgrade resolve")
			if err != nil {
				return err
			}
			d, err := upgrade.Resolve(root, args[0], n, note, open, a.movedBy(""), a.now())
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(d)
			}
			printResolved(a.out, d)
			return nil
		},
	}
	f := c.Flags()
	f.StringVar(&note, "note", "", "how the block was settled, or with --open why it is left to the operator (required)")
	f.BoolVar(&open, "open", false, "keep the block open for the operator, recording the note saying why")
	return c
}

// printResolved writes the decision resolve recorded: the block, its kind,
// its decision, and its note.
func printResolved(w io.Writer, d *upgrade.Decision) {
	what := "merged"
	if d.Decision == upgrade.DecisionOpen {
		what = "left open for the operator"
	}
	fmt.Fprintf(w, "%s block %d (%s): %s\n", d.Path, d.Block, d.Kind, what)
	fmt.Fprintf(w, "  note: %s\n", d.Note)
}

// blocksLabel names a file's or a session's count of blocks per decision:
// open and merged always, restored and approved when a block has them.
func blocksLabel(counts map[string]int) string {
	total := 0
	for _, n := range counts {
		total += n
	}
	if total == 0 {
		return "no blocks"
	}
	label := fmt.Sprintf("blocks %d open, %d merged", counts[upgrade.DecisionOpen], counts[upgrade.DecisionMerged])
	for _, d := range []string{upgrade.DecisionRestored, upgrade.DecisionApproved} {
		if n := counts[d]; n > 0 {
			label += fmt.Sprintf(", %d %s", n, d)
		}
	}
	return label
}

// printFileBlocks writes one file of a session: its status, its blocks as
// flai upgrade start left it with their decisions, notes, and
// conversations, the decisions that match no block, and its lines on disk
// with their classes.
func printFileBlocks(w io.Writer, s *upgrade.Session, fb *upgrade.FileBlocks) {
	fmt.Fprintf(w, "%s: %s, %s, in the template upgrade %s\n", fb.Path, fb.Class, fb.Status, sessionVersions(s))
	fmt.Fprintf(w, "%s, as flai upgrade start left the file\n", blocksLabel(fb.BlockCounts))
	for _, b := range fb.Blocks {
		fmt.Fprintf(w, "\nblock %d: %s, %s\n", b.ID, b.Kind, b.Decision)
		for _, side := range []struct {
			name  string
			lines []string
		}{{"base", b.Base}, {"template", b.Template}, {"project", b.Project}} {
			if len(side.lines) == 0 {
				fmt.Fprintf(w, "  %s: (none)\n", side.name)
				continue
			}
			fmt.Fprintf(w, "  %s:\n", side.name)
			for _, l := range side.lines {
				fmt.Fprintln(w, strings.TrimRight("    "+l, " \t"))
			}
		}
		if b.Note != "" {
			fmt.Fprintf(w, "  note: %s\n", b.Note)
			fmt.Fprintf(w, "  by %s at %s\n", b.By, b.At)
		}
		if len(b.Conversation) > 0 {
			fmt.Fprintln(w, "  conversation:")
			for _, m := range b.Conversation {
				fmt.Fprintf(w, "    %s at %s: %s\n", m.Author, m.At, strings.ReplaceAll(m.Text, "\n", "\n      "))
			}
		}
	}
	for _, d := range fb.Stale {
		fmt.Fprintf(w, "\nstale decision on block %d (%s), %s by %s at %s: the file as flai upgrade start left it has no such block now, so it is applied to none; resolve the block again\n  note: %s\n", d.Block, d.Kind, d.Decision, d.By, d.At, d.Note)
	}
	fmt.Fprintf(w, "\nlines on disk: %s\n", countsLabel(fb.Counts))
	for _, l := range fb.Lines {
		fmt.Fprintln(w, lineRow(l))
	}
}
