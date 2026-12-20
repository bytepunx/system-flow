package cmd

import (
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// blockSaid is what flai upgrade block --say answers: the block, the message
// added, and the block's conversation with it, oldest first.
type blockSaid struct {
	Path         string            `json:"path"`
	Block        int               `json:"block"`
	Message      upgrade.Message   `json:"message"`
	Conversation []upgrade.Message `json:"conversation"`
}

// blockActions checks that exactly one of a block's actions was given, and
// answers a refusal naming what to give otherwise.
func blockActions(p, block string, given []string) error {
	switch {
	case len(given) == 0:
		return fmt.Errorf("act on block %s of %s in the template upgrade: no action given; give --restore to put back the lines the merge dropped, --approve to keep the block as it is on disk, or --say \"<text>\" to add to its conversation", block, p)
	case len(given) > 1:
		return fmt.Errorf("act on block %s of %s in the template upgrade: %s given together, and a block takes one action at a time; run flai upgrade block once for each", block, p, strings.Join(given, " and "))
	}
	return nil
}

func newUpgradeBlockCmd(a *app) *cobra.Command {
	var restore, approve bool
	var say string
	c := &cobra.Command{
		Use:   "block <path> <block> --restore | --approve | --say <text>",
		Short: "Restore a template upgrade's block, approve it as it is, or add to its conversation",
		Long: `Act on one block of a file in the open template upgrade session, per
ADR-0398 §5 and §6. A block is named by its file, from the project's root,
and its number among the file's blocks as flai upgrade start left the file,
as flai upgrade status <path> lists them; those numbers never change during a
session. Give exactly one action.

--restore puts back, at the block's place in the worktree's file, the lines
the merge dropped: the project's lines of a conflict or a project-dropped
block, the template's of a template-dropped one. It records the block
restored, so its lines are settled, and sends the file back to pending if it
was approved and the restore changed it.

--approve keeps the block as it is on disk, changing nothing, and records it
approved, so its lines are settled: the operator accepts the erasure or the
merge it holds.

--say adds a message to the block's conversation, kept with the session's
state, leaving its decision as it is. While the template-upgrade host action
is on, the message asks flai serve for a merger run, and the merger answers
it, rewriting the block in the worktree when the message asks for that.

Each action records its author, FLAI_AGENT or the operator's login, and its
time. It refuses, writing nothing, with no session open, a path the session
does not hold, a block number the file does not have, no action or more than
one, and empty --say text. It works on the main checkout, from wherever in
the repository it runs. It prints what it did; --json prints the decision
recorded for --restore and --approve, and for --say the block, the message
added, and the block's conversation.`,
		Example: `  flai upgrade block CLAUDE.md 2 --restore
  flai upgrade block Makefile 1 --approve
  flai upgrade block CLAUDE.md 1 --say "keep the project's build line and the template's new test line"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var given []string
			for _, f := range []struct {
				name string
				on   bool
			}{{"--restore", restore}, {"--approve", approve}, {"--say", cmd.Flags().Changed("say")}} {
				if f.on {
					given = append(given, f.name)
				}
			}
			if err := blockActions(args[0], args[1], given); err != nil {
				return err
			}
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("act on block %q of %s in the template upgrade: the block is not a number from 1; give its number as flai upgrade status %s lists it", args[1], args[0], args[0])
			}
			root, err := a.sessionRoot("flai upgrade block")
			if err != nil {
				return err
			}
			by := a.movedBy("")
			if given[0] == "--say" {
				return a.sayOnBlock(root, args[0], n, say, by)
			}
			act := upgrade.Restore
			if approve {
				act = upgrade.ApproveBlock
			}
			d, err := act(root, args[0], n, by, a.now())
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(d)
			}
			printBlockDecided(a.out, d)
			return nil
		},
	}
	f := c.Flags()
	f.BoolVar(&restore, "restore", false, "put back the lines the merge dropped and record the block restored")
	f.BoolVar(&approve, "approve", false, "keep the block as it is on disk and record it approved")
	f.StringVar(&say, "say", "", "add this message to the block's conversation")
	return c
}

// sayOnBlock adds text by by to the conversation on block n of the file at
// p in the session open in the main checkout at root, and prints the
// message and the conversation.
func (a *app) sayOnBlock(root, p string, n int, text, by string) error {
	m, err := upgrade.Say(root, p, n, text, by, a.now())
	if err != nil {
		return err
	}
	clean := path.Clean(filepath.ToSlash(p))
	talk, err := upgrade.Conversation(root, clean, n)
	if err != nil {
		return err
	}
	if a.jsonOut {
		return a.printJSON(blockSaid{Path: clean, Block: n, Message: *m, Conversation: talk})
	}
	fmt.Fprintf(a.out, "%s block %d: added %s's message to its conversation, %s now\n", clean, n, m.Author, plural(len(talk), "message"))
	return nil
}

// printBlockDecided writes the decision restore or approve recorded: the
// block, its kind, and what was done.
func printBlockDecided(w io.Writer, d *upgrade.Decision) {
	what := "approved as it is on disk; it is settled"
	if d.Decision == upgrade.DecisionRestored {
		whose := "project's"
		if d.Kind == upgrade.ClassTemplateDropped {
			whose = "template's"
		}
		what = "restored: the " + whose + " lines are back in the worktree; it is settled"
	}
	fmt.Fprintf(w, "%s block %d (%s): %s\n", d.Path, d.Block, d.Kind, what)
}
