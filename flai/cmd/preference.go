package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai preference lists, adds, and strikes the operator's standing
// preferences, which the delegate decides by (S-1139, ADR-0433 §9).
func newPreferenceCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "preference",
		Short: "List, add, and strike the operator's standing preferences, which the delegate decides by",
		Long: `The operator's standing preferences are numbered rules in one document,
operator-preferences.md in the design folder's system folder (ADR-0433). The
delegate reads every one that applies on each run, and a decision cites one by
its number: flai thread decide --source P-03. When two disagree, a stated one
wins over an inferred one, then the narrower, then the newer.

Who adds an entry says what kind it is, and no flag does. The operator's is
stated. The delegate's, in a session flai serve started as the delegate, is
inferred. Every other session flai serve started is refused, and one with
FLAI_ROLE or FLAI_STORY set is taken for one. Only the operator strikes one.

The record is the main checkout's, wherever the command runs. What add and
strike write is committed on its own, unless --no-commit is given or the
project sets dashboard.autocommit: false. When the commit fails the entry
stands, and the output says why it is not committed.`,
		Example: `  flai preference list
  flai preference add "Prefer a library we already use" --applies "An option would add a dependency" --thread TH-0123
  flai preference strike P-03 --reason "no longer so"`,
	}
	c.AddCommand(newPreferenceListCmd(a), newPreferenceAddCmd(a), newPreferenceStrikeCmd(a))
	return c
}

func newPreferenceListCmd(a *app) *cobra.Command {
	var all bool
	c := &cobra.Command{
		Use:   "list",
		Short: "Print the preferences that apply, and with --all those struck too",
		Long: `Prints each preference that applies: its number, its kind, the day it was
written, its rule, when it applies, and the threads it came from. --all prints
the struck ones after them, with who struck each, when, and why. A project
without the record has none. What flai check would report on the record is
warned about on stderr, and the entries are printed all the same.

With --json, an object: path, exists, entries, with --all struck, and
problems.`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			root := cmp.Or(repo.MainRoot, repo.Root)
			if repo.MainAbsent != "" {
				root = repo.Root // a container's worktree has the record as its branch does
			}
			rec, err := preferences.ReadAt(root, repo.Manifest)
			if err != nil {
				return err
			}
			for _, p := range rec.Problems {
				a.logger().Warn("the record of preferences has a problem", "component", "preference", "path", rec.Path, "line", p.Line, "problem", p.Message)
			}
			if a.jsonOut {
				out := map[string]any{"path": rec.Path, "exists": rec.Exists, "entries": listed(rec.Entries), "problems": listed(rec.Problems)}
				if all {
					out["struck"] = listed(rec.Struck)
				}
				return a.printJSON(out)
			}
			if len(rec.Entries) == 0 {
				fmt.Fprintln(a.out, "no preference applies; add one with flai preference add")
			}
			for _, e := range rec.Entries {
				printPreference(a.out, e)
			}
			if all {
				for _, e := range rec.Struck {
					printPreference(a.out, e)
				}
			}
			return nil
		},
	}
	c.Flags().BoolVar(&all, "all", false, "print the struck preferences too")
	return c
}

func printPreference(w io.Writer, e preferences.Entry) {
	state := e.Kind + ", " + e.Since
	if e.Struck {
		state += "; struck " + e.On + " by " + e.By + ": " + e.Reason
	}
	fmt.Fprintf(w, "%s (%s) %s\n  applies: %s\n  threads: %s\n", e.ID, state, e.Rule, e.Applies, strings.Join(e.Threads, ", "))
}

func newPreferenceAddCmd(a *app) *cobra.Command {
	var opt preferences.AddOptions
	var noCommit bool
	c := &cobra.Command{
		Use:   "add <rule>",
		Short: "Add a preference: the operator's is stated, and the delegate's inferred",
		Long: `Adds a preference with the next number, counting the struck ones, and prints
it. The rule is one sentence on one line. --applies says when it applies, and
--thread names each thread it came from, which must exist. The first entry
makes the record.

The delegate infers a rule only from an answer that reversed it: each thread it
names must hold a decision of its own that the operator answered afterwards,
and no entry, struck or not, may name that thread already, so that one answer
gives one rule and a struck rule does not come back.

Nothing is written when an entry is refused. That is so as well for a rule an
entry that applies holds word for word, for a text with the shape of a secret,
and while flai check reports a preferences.entry problem on the record.`,
		Example: `  flai preference add "Prefer a library we already use" --applies "An option would add a dependency" --thread TH-0123`,
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			kind, err := preferenceKind(mcpserver.SessionFromEnv())
			if err != nil {
				return err
			}
			repo, err := a.recordProject("flai preference add")
			if err != nil {
				return err
			}
			opt.Rule, opt.Kind, opt.Now = args[0], kind, a.now()
			opt.ThreadExists = func(id string) bool { _, err := threads.Get(repo, id); return err == nil }
			if kind == preferences.Inferred {
				opt.OncePerThread = true
				if err := overruledOn(repo, opt.Threads); err != nil {
					return err
				}
			}
			e, err := preferences.Add(repo, opt)
			if err != nil {
				return preferenceRefused(err)
			}
			return a.preferenceWritten(repo, e, noCommit, "added", "docs: add the operator's preference "+e.ID)
		},
	}
	c.Flags().StringVar(&opt.Applies, "applies", "", "when the preference applies, on one line (required)")
	c.Flags().StringArrayVar(&opt.Threads, "thread", nil, "a thread the preference came from, such as TH-0123 (repeatable; at least one)")
	c.Flags().BoolVar(&noCommit, "no-commit", false, "write the record without committing it")
	return c
}

func newPreferenceStrikeCmd(a *app) *cobra.Command {
	var reason string
	var noCommit bool
	c := &cobra.Command{
		Use:   "strike <number>",
		Short: "Strike a preference, so that it no longer applies (the operator's)",
		Long: `Moves a preference below the heading Struck, with who struck it, when, and
why. It no longer applies and no decision may cite it, but it keeps its number,
so that a decision that cited it still leads to it, and no later entry takes
the number. Striking is the operator's alone: every session flai serve started,
the delegate's among them, is refused.`,
		Example: `  flai preference strike P-03 --reason "no longer so"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if mover() != workflow.MoverOperator {
				return fmt.Errorf("rule: striking a preference is the operator's alone (ADR-0433): name the one you find wrong, and why, on a thread or in your log; they can run flai preference strike %s", args[0])
			}
			repo, err := a.recordProject("flai preference strike")
			if err != nil {
				return err
			}
			e, err := preferences.Strike(repo, preferences.StrikeOptions{ID: args[0], By: a.striker(repo), Reason: reason, Now: a.now()})
			if err != nil {
				return preferenceRefused(err)
			}
			return a.preferenceWritten(repo, e, noCommit, "struck", "docs: strike the operator's preference "+e.ID)
		},
	}
	c.Flags().StringVar(&reason, "reason", "", "why it no longer applies, on one line")
	c.Flags().BoolVar(&noCommit, "no-commit", false, "write the record without committing it")
	return c
}

// striker is the name a strike carries: the operator's, as the config gives
// it, else the project's owner.
func (a *app) striker(repo *workitem.Repo) string {
	if by := a.author(); by != "agent" {
		return by
	}
	return cmp.Or(repo.Manifest.Owner, "the operator")
}

// listed is list, or an empty one for nil, which JSON prints as [].
func listed[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// preferenceKind is the kind of an entry the session e adds: inferred in the
// delegate's, as mcpserver.RefuseDecision knows it, and stated in the
// operator's own, which has no role, story, or mark of flai serve. Any other
// session is refused.
func preferenceKind(e mcpserver.SessionEnv) (string, error) {
	switch {
	case e.Role == guard.RoleDecide && e.StartedBy == guard.StartedByServe:
		return preferences.Inferred, nil
	case e.Role == "" && e.Story == "" && e.StartedBy != guard.StartedByServe:
		return preferences.Stated, nil
	}
	return "", errors.New("rule: only the operator, and the delegate in a session flai serve started as it, add a preference (ADR-0433): ask the operator on a thread, and say what to run: flai preference add \"<rule>\" --applies \"<when>\" --thread TH-nnnn")
}

// overruledOn refuses the threads the delegate may infer no rule from: those
// with no decision of its own that the operator answered afterwards.
func overruledOn(repo *workitem.Repo, ids []string) error {
	for _, id := range ids {
		th, err := threads.Get(repo, id)
		if err != nil {
			return fmt.Errorf("rule: %w: name the thread the operator reversed your decision on", err)
		}
		if !th.OperatorAnsweredDecision(repo) {
			return fmt.Errorf("rule: the delegate infers a preference only from an answer that reversed it (ADR-0433), and %s holds no decision of the delegate's that the operator answered afterwards: infer nothing from it", th.ID)
		}
	}
	return nil
}

// preferenceRefused marks a write the record refused as a rule's.
func preferenceRefused(err error) error {
	var refused *preferences.RefusedError
	if errors.As(err, &refused) {
		return fmt.Errorf("rule: %w", err)
	}
	return err
}

// recordProject is the project of the main checkout, wherever the command what
// runs, since the record of preferences is that checkout's.
func (a *app) recordProject(what string) (*workitem.Repo, error) {
	repo, err := a.project()
	if err != nil || !repo.IsWorktree() && repo.MainAbsent == "" {
		return repo, err
	}
	if err := repo.RequireMain(what); err != nil {
		return nil, err
	}
	return a.openProjectAt(repo.MainRoot, workitem.Open)
}

// preferenceWritten commits the record alone and prints the entry e, which
// was added or struck, and what became of the commit.
func (a *app) preferenceWritten(repo *workitem.Repo, e preferences.Entry, noCommit bool, done, message string) error {
	out := struct {
		preferences.Entry
		Path        string `json:"path"`
		Committed   bool   `json:"committed"`
		Commit      string `json:"commit,omitempty"`
		CommitError string `json:"commit_error,omitempty"`
	}{Entry: e, Path: preferences.Path(repo.Manifest)}
	if !noCommit && repo.Manifest.Autocommit() {
		sha, err := a.commitAlone(repo.Root, message, out.Path)
		if err != nil {
			out.CommitError = err.Error()
			a.logger().Warn("the record of preferences is not committed", "component", "preference", "path", out.Path, "err", err)
		}
		out.Commit, out.Committed = sha, sha != ""
	}
	if a.jsonOut {
		return a.printJSON(out)
	}
	fmt.Fprintf(a.out, "%s %s\n", done, e.ID)
	printPreference(a.out, e)
	switch {
	case out.Committed:
		fmt.Fprintf(a.out, "  committed %s\n", out.Commit)
	case out.CommitError != "":
		fmt.Fprintf(a.out, "  %s, not committed: %s\n", done, out.CommitError)
	}
	return nil
}

// commitAlone commits the file at path in the checkout at root, and nothing
// else that changed there, and answers the commit, or an error saying why
// there is none.
func (a *app) commitAlone(root, message, path string) (string, error) {
	if _, err := a.runner.Run(root, "git", "rev-parse", "--is-inside-work-tree"); err != nil {
		return "", fmt.Errorf("%s is in no git repository", root)
	}
	if _, err := a.runner.Run(root, "git", "add", "--", path); err != nil {
		return "", err
	}
	if _, err := a.runner.Run(root, "git", "commit", "--quiet", "-m", message, "--", path); err != nil {
		return "", err
	}
	sha, err := a.runner.Run(root, "git", "rev-parse", "--short", "HEAD")
	return strings.TrimSpace(sha), err
}
