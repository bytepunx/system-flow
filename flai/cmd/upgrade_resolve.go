package cmd

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// storyDecision is a decision on a block of a story's rebase merge as flai
// upgrade resolve --story and block --story --json print it: the decision as
// for the template upgrade, with the story added, and the paths it staged
// once every file was approved.
type storyDecision struct {
	Story  string   `json:"story"`
	Staged []string `json:"staged"`
	*upgrade.Decision
}

func newUpgradeResolveCmd(a *app) *cobra.Command {
	var note, story string
	var open bool
	c := &cobra.Command{
		Use:   "resolve <path> <block> --note <text> [--open] [--story S-nnnn]",
		Short: "Record how a block of a template upgrade's file, or of a story's rebase merge, was settled, with a note",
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

With --story S-nnnn it records the decision in that story's rebase merge, per
ADR-0400 §3 and §4: the merger runs it for each block it settles in the
story's worktree, the block numbered as the rebase's stop left the file. A
merged decision that leaves every block of the file settled approves the
file as it is on disk, and once every file of the merge is approved it stages
them in the story's worktree, so that the story's next flai stream sync
continues the rebase, and says so.

It refuses, writing nothing, with no session open, a path the session does
not hold, a block number the file does not have, and an empty note. It works
on the main checkout, from wherever in the repository it runs. It prints the
block and its decision; --json prints the decision recorded, and with
--story the story and the paths staged too.`,
		Example: `  flai upgrade resolve CLAUDE.md 1 --note "kept the project's build line over the template's"
  flai upgrade resolve Makefile 2 --open --note "the project and the template name the test target differently"
  flai upgrade resolve --story S-0042 flai/cmd/root.go 1 --note "kept the story's new flag beside main's"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := mergeStory(story, "flai upgrade resolve")
			if err != nil {
				return err
			}
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("resolve block %q of %s in %s: the block is not a number from 1; give its number as flai upgrade status %s lists it", args[1], args[0], sessionName(id), statusArgs(id, args[0]))
			}
			root, err := a.sessionRoot("flai upgrade resolve")
			if err != nil {
				return err
			}
			d, err := upgrade.ResolveIn(sessionStore(root, id), args[0], n, note, open, a.movedBy(""), a.now())
			if err != nil {
				return err
			}
			return a.printDecided(root, id, d, printResolved)
		},
	}
	f := c.Flags()
	f.StringVar(&note, "note", "", "how the block was settled, or with --open why it is left to the operator (required)")
	f.BoolVar(&open, "open", false, "keep the block open for the operator, recording the note saying why")
	f.StringVar(&story, "story", "", storyFlagHelp)
	return c
}

// sessionName names the session a command works on: story's rebase merge,
// or the template upgrade when story is "".
func sessionName(story string) string {
	if story == "" {
		return "the template upgrade"
	}
	return story + "'s rebase merge"
}

// statusArgs is what follows flai upgrade status to list the file at p of
// the session a command works on.
func statusArgs(story, p string) string {
	if story == "" {
		return p
	}
	return "--story " + story + " " + p
}

// printDecided prints the decision d recorded on a block of the session a
// command works on in the main checkout at root, with text in text; in
// story's rebase merge it first stages every file once each is approved and
// says so (ADR-0400 §4).
func (a *app) printDecided(root, story string, d *upgrade.Decision, text func(io.Writer, *upgrade.Decision)) error {
	if story == "" {
		if a.jsonOut {
			return a.printJSON(d)
		}
		text(a.out, d)
		return nil
	}
	staged, err := a.stageIfApproved(root, story)
	if err != nil {
		return fmt.Errorf("recorded block %d of %s in %s's rebase merge, but staging its approved files failed: %w", d.Block, d.Path, story, err)
	}
	if a.jsonOut {
		return a.printJSON(storyDecision{Story: story, Staged: nonNil(staged), Decision: d})
	}
	text(a.out, d)
	printStaged(a.out, story, staged)
	return nil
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

// fileView is how printFileBlocks names the session a file is of: the
// session, what left the file as its blocks are numbered, and the names of a
// block's three copies, base, then the side laid down first, then the side
// layered over it.
type fileView struct {
	session string
	origin  string
	sides   [3]string
}

// upgradeView names the template upgrade session s.
func upgradeView(s *upgrade.Session) fileView {
	return fileView{session: "the template upgrade " + sessionVersions(s), origin: "flai upgrade start", sides: [3]string{"base", "template", "project"}}
}

// rebaseView names the story's rebase merge m (ADR-0400 §2): main's copy is
// the side laid down first, the story's the side layered over it.
func rebaseView(m *upgrade.RebaseMerge) fileView {
	return fileView{session: rebaseLabel(m), origin: "the rebase's stop", sides: [3]string{"base", "main", "story"}}
}

// printFileBlocks writes one file of a session, named by v: its status, its
// blocks as the session's start left it with their decisions, notes, and
// conversations, the decisions that match no block, and its lines on disk
// with their classes.
func printFileBlocks(w io.Writer, v fileView, fb *upgrade.FileBlocks) {
	fmt.Fprintf(w, "%s: %s, %s, in %s\n", fb.Path, fb.Class, fb.Status, v.session)
	fmt.Fprintf(w, "%s, as %s left the file\n", blocksLabel(fb.BlockCounts), v.origin)
	for _, b := range fb.Blocks {
		fmt.Fprintf(w, "\nblock %d: %s, %s\n", b.ID, b.Kind, b.Decision)
		for _, side := range []struct {
			name  string
			lines []string
		}{{v.sides[0], b.Base}, {v.sides[1], b.Template}, {v.sides[2], b.Project}} {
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
		fmt.Fprintf(w, "\nstale decision on block %d (%s), %s by %s at %s: the file as %s left it has no such block now, so it is applied to none; resolve the block again\n  note: %s\n", d.Block, d.Kind, d.Decision, d.By, d.At, v.origin, d.Note)
	}
	fmt.Fprintf(w, "\nlines on disk: %s\n", countsLabel(fb.Counts))
	for _, l := range fb.Lines {
		fmt.Fprintln(w, lineRow(l))
	}
}
