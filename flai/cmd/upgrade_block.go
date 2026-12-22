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
	Story        string            `json:"story,omitempty"` // the story whose rebase merge holds the block, with --story
	Path         string            `json:"path"`
	Block        int               `json:"block"`
	Message      upgrade.Message   `json:"message"`
	Conversation []upgrade.Message `json:"conversation"`
}

// blockActions checks that exactly one of a block's actions was given, and
// answers a refusal naming what to give otherwise; story names the rebase
// merge the block is of, "" for the template upgrade.
func blockActions(story, p, block string, given []string) error {
	switch {
	case len(given) == 0:
		return fmt.Errorf("act on block %s of %s in %s: no action given; give --restore to put back the lines the merge dropped, --approve to keep the block as it is on disk, or --say \"<text>\" to add to its conversation", block, p, sessionName(story))
	case len(given) > 1:
		return fmt.Errorf("act on block %s of %s in %s: %s given together, and a block takes one action at a time; run flai upgrade block once for each", block, p, sessionName(story), strings.Join(given, " and "))
	}
	return nil
}

func newUpgradeBlockCmd(a *app) *cobra.Command {
	var restore, approve bool
	var say, story string
	c := &cobra.Command{
		Use:   "block <path> <block> --restore | --approve | --say <text> [--story S-nnnn]",
		Short: "Restore a block of a template upgrade or a story's rebase merge, approve it as it is, or add to its conversation",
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

With --story S-nnnn it acts on a block of that story's rebase merge, per
ADR-0400 §4 and §8, numbered as the rebase's stop left the file: --restore
puts back the story's lines of a conflict, in place of main's. A file is
approved once none of its blocks is open, and once every file of the merge
is approved a restore or an approve stages them in the story's worktree, so
that the story's next flai stream sync continues the rebase, and says so.
While the rebase-merge host action is on, a message asks flai serve for a
merger run in the story's worktree.

Each action records its author, FLAI_AGENT or the operator's login, and its
time. It refuses, writing nothing, with no session open, a path the session
does not hold, a block number the file does not have, no action or more than
one, and empty --say text. It works on the main checkout, from wherever in
the repository it runs. It prints what it did; --json prints the decision
recorded for --restore and --approve, and for --say the block, the message
added, and the block's conversation; with --story, the story too, and for
--restore and --approve the paths staged.`,
		Example: `  flai upgrade block CLAUDE.md 2 --restore
  flai upgrade block Makefile 1 --approve
  flai upgrade block CLAUDE.md 1 --say "keep the project's build line and the template's new test line"
  flai upgrade block --story S-0042 flai/cmd/root.go 1 --say "keep both flags, the story's after main's"`,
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
			id, err := mergeStory(story, "flai upgrade block")
			if err != nil {
				return err
			}
			if err := blockActions(id, args[0], args[1], given); err != nil {
				return err
			}
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("act on block %q of %s in %s: the block is not a number from 1; give its number as flai upgrade status %s lists it", args[1], args[0], sessionName(id), statusArgs(id, args[0]))
			}
			root, err := a.sessionRoot("flai upgrade block")
			if err != nil {
				return err
			}
			st, by := sessionStore(root, id), a.movedBy("")
			if given[0] == "--say" {
				return a.sayOnBlock(st, id, args[0], n, say, by)
			}
			act := upgrade.RestoreIn
			if approve {
				act = upgrade.ApproveBlockIn
			}
			d, err := act(st, args[0], n, by, a.now())
			if err != nil {
				return err
			}
			return a.printDecided(root, id, d, func(w io.Writer, d *upgrade.Decision) { printBlockDecided(w, id, d) })
		},
	}
	f := c.Flags()
	f.BoolVar(&restore, "restore", false, "put back the lines the merge dropped and record the block restored")
	f.BoolVar(&approve, "approve", false, "keep the block as it is on disk and record it approved")
	f.StringVar(&say, "say", "", "add this message to the block's conversation")
	f.StringVar(&story, "story", "", storyFlagHelp)
	return c
}

// sayOnBlock adds text by by to the conversation on block n of the file at
// p in the session st keeps, story's rebase merge or, with story "", the
// template upgrade, and prints the message and the conversation.
func (a *app) sayOnBlock(st upgrade.Store, story, p string, n int, text, by string) error {
	m, err := upgrade.SayIn(st, p, n, text, by, a.now())
	if err != nil {
		return err
	}
	clean := path.Clean(filepath.ToSlash(p))
	talk, err := upgrade.ConversationIn(st, clean, n)
	if err != nil {
		return err
	}
	if a.jsonOut {
		return a.printJSON(blockSaid{Story: story, Path: clean, Block: n, Message: *m, Conversation: talk})
	}
	fmt.Fprintf(a.out, "%s block %d: added %s's message to its conversation, %s now\n", clean, n, m.Author, plural(len(talk), "message"))
	return nil
}

// printBlockDecided writes the decision restore or approve recorded: the
// block, its kind, and what was done; story names the rebase merge the block
// is of, whose sides are the story's and main's, "" for the template upgrade.
func printBlockDecided(w io.Writer, story string, d *upgrade.Decision) {
	what := "approved as it is on disk; it is settled"
	if d.Decision == upgrade.DecisionRestored {
		whose := "project's"
		switch {
		case story != "" && d.Kind == upgrade.ClassTemplateDropped:
			whose = "main's"
		case story != "":
			whose = "story's"
		case d.Kind == upgrade.ClassTemplateDropped:
			whose = "template's"
		}
		what = "restored: the " + whose + " lines are back in the worktree; it is settled"
	}
	fmt.Fprintf(w, "%s block %d (%s): %s\n", d.Path, d.Block, d.Kind, what)
}
