package cmd

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// addUpgradeSessionCmds adds the subcommands of a template upgrade session
// (ADR-0398 §8) to flai upgrade.
func addUpgradeSessionCmds(c *cobra.Command, a *app) {
	c.AddCommand(newUpgradeStartCmd(a), newUpgradeStatusCmd(a), newUpgradeApproveCmd(a), newUpgradeBlockCmd(a), newUpgradeResolveCmd(a), newUpgradeFinishCmd(a), newUpgradeAbandonCmd(a))
}

// sessionMain opens the project and answers its main checkout, where a
// template upgrade session keeps its state, from wherever in the repository
// flai runs: a story's worktree or the upgrade's own. what names the command
// for the refusal when the main checkout is not here.
func (a *app) sessionMain(what string) (*workitem.Repo, error) {
	repo, err := a.project()
	if err != nil {
		return nil, err
	}
	if err := repo.RequireMain(what); err != nil {
		return nil, err
	}
	return mainCheckoutRepo(repo)
}

// sessionRoot is the main checkout's root, as sessionMain finds it.
func (a *app) sessionRoot(what string) (string, error) {
	repo, err := a.sessionMain(what)
	if err != nil {
		return "", err
	}
	return repo.Root, nil
}

// sessionVersions names a session's versions, from and to.
func sessionVersions(s *upgrade.Session) string {
	return fmt.Sprintf("from %s to %s", s.From, s.To)
}

// storyFlagHelp is the --story flag's help on flai upgrade status, resolve,
// and block (ADR-0400 §8).
const storyFlagHelp = "work on this story's rebase merge, S-nnnn, in place of the template upgrade session"

// mergeStory is the story --story names, as flai writes its ID, refusing
// what is not a story's ID; "" when --story is not given, for the template
// upgrade session. what names the command for the refusal.
func mergeStory(story, what string) (string, error) {
	if story == "" {
		return "", nil
	}
	id := workitem.CanonicalID(story)
	if !storyIDName.MatchString(id) {
		return "", fmt.Errorf("%s --story %s: it is not a story's ID; give the story whose rebase merge to work on as S-nnnn", what, story)
	}
	return id, nil
}

// sessionStore is the session the command works on in the main checkout at
// root: the story's rebase merge, or the template upgrade session when story
// is "".
func sessionStore(root, story string) upgrade.Store {
	if story == "" {
		return upgrade.TemplateStore(root)
	}
	return upgrade.RebaseStore(root, story)
}

// rebaseLabel names a story's rebase merge in what the commands print: its
// story, its round, its branch, and the commit of main it rebases onto.
func rebaseLabel(m *upgrade.RebaseMerge) string {
	return fmt.Sprintf("%s's rebase merge, round %d, of %s onto %s", m.Story, m.Round, m.Branch, shortCommit(m.Main))
}

// stageIfApproved stages every file of story's rebase merge in the main
// checkout at root once each is approved (ADR-0400 §4), and answers the
// paths staged, none while a file is pending.
func (a *app) stageIfApproved(root, story string) ([]string, error) {
	all, _, err := upgrade.AllApproved(upgrade.RebaseStore(root, story))
	if err != nil || !all {
		return nil, err
	}
	return upgrade.StageRebase(a.runner, root, story)
}

// printStaged says that every file of story's rebase merge is approved and
// staged in the story's worktree, so that its next sync continues the rebase;
// nothing when none was staged.
func printStaged(w io.Writer, story string, staged []string) {
	if len(staged) == 0 {
		return
	}
	fmt.Fprintf(w, "every file of %s's rebase merge is approved: staged %s in its worktree (%s); the next flai stream sync continues the rebase\n", story, plural(len(staged), "file"), strings.Join(staged, ", "))
}

func newUpgradeStartCmd(a *app) *cobra.Command {
	var tplRepo, ref string
	var vars []string
	c := &cobra.Command{
		Use:   "start",
		Short: "Start a template upgrade session on its own branch and worktree",
		Long: `Start a template upgrade session, per ADR-0398. It resolves the version
to apply as flai upgrade does, from --ref, --template, and system-flow.yaml,
and refuses when the project is at that version already and no --var is
given, and when the lock cannot be read.

It works on the main checkout, from wherever in the repository it runs. It
refuses while a session is open, and while the main checkout has uncommitted
files outside the folders flai writes, naming them. It refuses while the main
checkout is not on the project's main branch, naming both branches and the
way back: main is the first that exists of the local branch origin's default
names, main, master, and the branch checked out. It refuses while a branch
such as template-upgrade is in the way of the upgrade's own, naming it and the
git branch -m that clears it. A refusal changes nothing. It cuts the branch
template-upgrade/v<to> from main's head commit, adds its worktree at
.flai-cache/upgrade/worktree, applies the new template there as flai upgrade
--replace-all --force applies it, with the lock and the manifest's template
fields, and commits that on the branch. Main and the main checkout's files
are not changed.

It renders the old template again as the merge base, as flai upgrade diff
does, and says whether it could, or why not. It prints the branch, the
worktree, the versions, and each file the upgrade changed with its class,
every one pending, then the next steps: flai upgrade status, approve, finish,
or abandon. --json prints the session.`,
		Example: `  flai upgrade start
  flai upgrade start --ref 1.0.60
  flai upgrade start --var team=billing   # re-apply the version the project is at with a new value`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			given, err := givenVars(vars)
			if err != nil {
				return err
			}
			main, err := a.sessionMain("flai upgrade start")
			if err != nil {
				return err
			}
			// off main the lock is another branch's, so this comes before the
			// version is judged by it
			if err := upgrade.RequireStartable(a.runner, main.Root, ""); err != nil {
				return err
			}
			u, ok, err := a.resolveUpgradeIn(main, tplRepo, ref, false, false)
			if err != nil || !ok {
				return err
			}
			if !a.jsonOut {
				fmt.Fprintf(a.out, "template %s at %s: %s\n", targetLabel(u.src), u.m.Version, u.target.Reason)
			}
			if u.m.Version == u.at && len(given) == 0 {
				return fmt.Errorf("already at template %s: nothing to upgrade; --var re-applies it with a new value", u.m.Version)
			}
			if u.lkErr != nil {
				return u.lkErr
			}
			opt, defaulted, err := u.options(given)
			if err != nil {
				return err
			}
			if !a.jsonOut {
				for _, name := range defaulted {
					fmt.Fprintf(a.out, "%s has no recorded value: rendering with its default %q (flai upgrade start --var %s=value sets it)\n", name, opt.Vars[name], name)
				}
			}
			base, err := upgrade.RenderBase(a.runner, main.Root, a.templateCacheDir(), main.Manifest, u.lk)
			if err != nil {
				return err
			}
			now := a.now()
			s, err := upgrade.Start(upgrade.StartOptions{
				Runner:   a.runner,
				Root:     main.Root,
				Manifest: u.m,
				Source:   u.src,
				Options:  opt,
				Lock:     u.lk,
				From:     u.at,
				Base:     base,
				Vars:     lockVars(opt.Vars),
				WriteFields: func(path string) error {
					return writeTemplateFields(path, u.src, u.fields, u.m.Version, now)
				},
				By:  a.movedBy(""),
				Now: now,
			})
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(s)
			}
			printStarted(a.out, s, base)
			return nil
		},
	}
	f := c.Flags()
	f.StringVar(&tplRepo, "template", "", "template git URL or local directory (default: the manifest's template.repo)")
	f.StringVar(&ref, "ref", "", "template branch, tag, or commit to apply, as flai upgrade takes it; 1.0.60 matches v1.0.60 (default: the version flai upgrade would apply)")
	f.StringArrayVar(&vars, "var", nil, "set a template variable the manifest does not hold, name=value (repeatable), as flai upgrade takes it; re-applies the version the project is at")
	return c
}

// printStarted writes a session start opened: its branch, worktree,
// versions, base, files, and the next steps.
func printStarted(w io.Writer, s *upgrade.Session, base *upgrade.Base) {
	fmt.Fprintf(w, "started a template upgrade %s\n", sessionVersions(s))
	fmt.Fprintf(w, "branch:   %s\n", s.Branch)
	fmt.Fprintf(w, "worktree: %s\n", s.Worktree)
	fmt.Fprintf(w, "base:     %s\n", baseLabel(base))
	if len(s.Files) == 0 {
		fmt.Fprintln(w, "the upgrade changed no file")
	} else {
		fmt.Fprintf(w, "%d file(s), each pending:\n", len(s.Files))
	}
	for _, f := range s.Files {
		fmt.Fprintf(w, "  %-9s %s\n", f.Class, f.Path)
	}
	fmt.Fprintln(w, "next:")
	fmt.Fprintln(w, "  flai upgrade status [<path>]     the files, their status, and their lines per class, or one file's blocks")
	fmt.Fprintln(w, "  flai upgrade block <path> <n>    restore a block, approve it as it is, or --say something about it")
	fmt.Fprintln(w, "  flai upgrade approve <path>...   approve files as they are in the worktree (--all for every pending one)")
	fmt.Fprintln(w, "  flai upgrade finish              land the branch on main once every file is approved")
	fmt.Fprintln(w, "  flai upgrade abandon             end the session without landing it")
}

// storyFileBlocks is one file of a story's rebase merge as flai upgrade
// status --story <path> --json prints it: the file as for the template
// upgrade, with the story added.
type storyFileBlocks struct {
	Story string `json:"story"`
	*upgrade.FileBlocks
}

func newUpgradeStatusCmd(a *app) *cobra.Command {
	var story string
	c := &cobra.Command{
		Use:   "status [<path>]",
		Short: "Show the open template upgrade session or a story's rebase merge, each file's status, or one file's blocks",
		Long: `Show the template upgrade session open in the main checkout, per ADR-0398
§5 and §8: its versions, branch, and worktree, how many files are pending and
approved, how many blocks are open and merged, and restored and approved when
any is, and each file with its status, its class from flai upgrade start, its
count of lines per class as the worktree holds it now, and its count of
blocks per decision likewise. An approved file changed on disk since its
approval goes back to pending first.

With a path, from the project's root, it shows that file: its blocks as flai
upgrade start left the file, each with its number, kind, base, template, and
project text, decision, and note, as flai upgrade resolve and flai upgrade
block record them, and its conversation, each message with its author and
time, oldest first; any recorded decision whose block no longer matches,
applied to none; then the file's lines as the worktree holds them now, each
with its class, settled in the place of a block merged, restored, or
approved. A block's number is the one flai upgrade resolve and flai upgrade
block take, and never changes during a session.

With --story S-nnnn it shows that story's rebase merge in place of the
template upgrade session, per ADR-0400 §8: the merge's round, the story's
branch and the commit of main it rebases onto, and the story's worktree,
then its files and their blocks as above. A block's copies are base, main,
and story, and its numbers are those the rebase's stop left. With no merge
open for the story it exits 1 saying so; --json prints the merge under
rebase, and a file with the story added.

It works on the main checkout, from wherever in the repository it runs. With
no session open it exits 1 saying so. --json prints the same as an object.`,
		Example: `  flai upgrade status
  flai upgrade status CLAUDE.md
  flai --json upgrade status
  flai upgrade status --story S-0042 flai/cmd/root.go`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := mergeStory(story, "flai upgrade status")
			if err != nil {
				return err
			}
			root, err := a.sessionRoot("flai upgrade status")
			if err != nil {
				return err
			}
			st := sessionStore(root, id)
			if len(args) == 1 {
				return a.printSessionFile(root, id, st, args[0])
			}
			status, err := upgrade.StatusIn(st)
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(status)
			}
			printStatus(a.out, status)
			return nil
		},
	}
	c.Flags().StringVar(&story, "story", "", storyFlagHelp)
	return c
}

// printSessionFile prints the file at p of the session st keeps in the main
// checkout at root, story's rebase merge or, with story "", the template
// upgrade session.
func (a *app) printSessionFile(root, story string, st upgrade.Store, p string) error {
	fb, err := upgrade.StartBlocksIn(st, p)
	if err != nil {
		return err
	}
	if story == "" {
		if a.jsonOut {
			return a.printJSON(fb)
		}
		s, err := upgrade.Load(root)
		if err != nil {
			return err
		}
		printFileBlocks(a.out, upgradeView(s), fb)
		return nil
	}
	if a.jsonOut {
		return a.printJSON(storyFileBlocks{Story: story, FileBlocks: fb})
	}
	m, err := upgrade.LoadRebase(root, story)
	if err != nil {
		return err
	}
	printFileBlocks(a.out, rebaseView(m), fb)
	return nil
}

// printStatus writes a session's header line and one line per file: its
// status, class, path, count of lines per class, and count of blocks per
// decision.
func printStatus(w io.Writer, st *upgrade.Status) {
	if m := st.Rebase; m != nil {
		fmt.Fprintf(w, "%s in %s, replaying %s: %d pending, %d approved; %s\n", rebaseLabel(m), m.Worktree, shortCommit(m.Replayed), st.Pending, st.Approved, blocksLabel(st.BlockCounts))
	} else {
		s := st.Session
		fmt.Fprintf(w, "template upgrade %s on %s in %s: %d pending, %d approved; %s\n", sessionVersions(s), s.Branch, s.Worktree, st.Pending, st.Approved, blocksLabel(st.BlockCounts))
	}
	width := 0
	for _, f := range st.Files {
		width = max(width, len(f.Path))
	}
	for _, f := range st.Files {
		fmt.Fprintf(w, "  %-8s %-9s %-*s  %s; %s\n", f.Status, f.Class, width, f.Path, countsLabel(f.Counts), blocksLabel(f.BlockCounts))
	}
}

// upgradeApproveArgs checks that approve was given paths or --all, not both
// and not neither.
func upgradeApproveArgs(paths []string, all bool) error {
	switch {
	case all && len(paths) > 0:
		return fmt.Errorf("approve in the template upgrade: give paths or --all, not both (%s); --all approves every pending file", strings.Join(paths, ", "))
	case !all && len(paths) == 0:
		return errors.New("approve in the template upgrade: give the paths to approve, as flai upgrade status lists them, or --all for every pending file")
	}
	return nil
}

func newUpgradeApproveCmd(a *app) *cobra.Command {
	var all bool
	c := &cobra.Command{
		Use:   "approve <path>... | --all",
		Short: "Approve files of the template upgrade as they are in its worktree",
		Long: `Approve each path of the open template upgrade session as the file is on
disk in the upgrade's worktree, per ADR-0398 §5, recording its hash, who
approved it, and when; --all approves every pending file. A path is given
from the project's root, as flai upgrade status lists it; one the session
does not hold is refused before anything is approved. A file changed on disk
after its approval goes back to pending.

It works on the main checkout, from wherever in the repository it runs. It
prints the paths approved, or that none was pending. --json prints them as
{"approved": [...]}.`,
		Example: `  flai upgrade approve CLAUDE.md design/conventions/git.md
  flai upgrade approve --all`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := upgradeApproveArgs(args, all); err != nil {
				return err
			}
			root, err := a.sessionRoot("flai upgrade approve")
			if err != nil {
				return err
			}
			by, now := a.movedBy(""), a.now()
			var approved []string
			if all {
				approved, err = upgrade.ApproveAll(root, by, now)
			} else {
				approved, err = upgrade.Approve(root, args, by, now)
			}
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]any{"approved": approved})
			}
			if len(approved) == 0 {
				fmt.Fprintln(a.out, "no file was pending: nothing approved")
				return nil
			}
			fmt.Fprintf(a.out, "approved %d file(s):\n", len(approved))
			for _, p := range approved {
				fmt.Fprintf(a.out, "  %s\n", p)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&all, "all", false, "approve every pending file of the template upgrade")
	return c
}

func newUpgradeFinishCmd(a *app) *cobra.Command {
	var trailers []string
	c := &cobra.Command{
		Use:   "finish",
		Short: "Land the template upgrade on main once every file is approved",
		Long: `Land the open template upgrade session on main, per ADR-0398 §7. It
refuses while a file is pending, naming the files, after sending back to
pending each approved file changed on disk since. It refuses while the main
checkout is not on the project's main branch, which it tells as flai upgrade
start does, and the session stays open. It commits the worktree on
the upgrade branch with the lock's applied time and the manifest's template
fields, and merges main into the branch when main moved since the session
started; a path that conflicts goes back to pending and it stops. It runs
flai check --strict on the worktree and refuses on a finding that fails it.

It merges the branch into main with --no-ff in the main checkout, in one
commit whose subject is "chore: upgrade the template from v<from> to v<to>"
and whose body lists the paths added, merged, replaced, removed, and settled
by hand, ended by each --trailer. It then removes the worktree and the
branch and keeps the session under .flai-cache/upgrade/finished/v<to>.json.
It pushes nothing.

It works on the main checkout, from wherever in the repository it runs. It
prints the merge commit, its message, and the record's path. --json prints
the same as an object.`,
		Example: `  flai upgrade finish
  flai upgrade finish --trailer "Co-Authored-By: Name <name@example.com>"`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := a.sessionRoot("flai upgrade finish")
			if err != nil {
				return err
			}
			s, err := upgrade.Load(root)
			if err != nil {
				return err
			}
			now := a.now()
			src := template.Source{Repo: s.Repo, Ref: s.Ref, Local: template.IsLocal(s.Repo)}
			if src.Local {
				src.Dir = s.Repo
			}
			f, err := upgrade.Finish(upgrade.FinishOptions{
				Runner: a.runner,
				Root:   root,
				WriteFields: func(path string) error {
					return writeTemplateFields(path, src, templateFields{}, s.To, now)
				},
				Check:    a.checkUpgradeWorktree,
				Trailers: trailers,
				By:       a.movedBy(""),
				Now:      now,
			})
			var pending *upgrade.PendingError
			if errors.As(err, &pending) {
				return &exitError{code: 1, msg: pending.Error()}
			}
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(f)
			}
			fmt.Fprintf(a.out, "landed the template upgrade %s on main as %s\n\n", sessionVersions(f.Session), f.Commit)
			fmt.Fprintln(a.out, strings.TrimRight(f.Message, "\n"))
			fmt.Fprintf(a.out, "\nrecord: %s\n", f.Record)
			return nil
		},
	}
	c.Flags().StringArrayVar(&trailers, "trailer", nil, "trailer line that ends the merge commit's message (repeatable)")
	return c
}

// checkUpgradeWorktree runs flai check --strict on the project in the
// template upgrade's worktree wt, in process, and answers an error naming
// the findings that fail it.
func (a *app) checkUpgradeWorktree(wt string) error {
	repo, err := a.openProjectAt(wt, workitem.OpenUnchecked)
	if err != nil {
		return fmt.Errorf("open the project in %s to run flai check --strict: %w", wt, err)
	}
	res, err := check.RunScoped(repo, a.runner, a.now())
	if err != nil {
		return fmt.Errorf("run flai check --strict in %s: %w", wt, err)
	}
	if res.OK(true) {
		return nil
	}
	const shown = 10
	var lines []string
	for _, f := range res.Findings {
		if f.Outside || (f.Level != "error" && f.Level != "warning") {
			continue
		}
		if len(lines) == shown {
			lines = append(lines, "…")
			break
		}
		lines = append(lines, fmt.Sprintf("%s:%d: %s: %s: %s", f.Path, f.Line, f.Level, f.Rule, f.Message))
	}
	return fmt.Errorf("flai check --strict finds %d error(s) and %d warning(s) (run it in %s for all of them):\n  %s", res.Errors, res.Warnings, filepath.Clean(wt), strings.Join(lines, "\n  "))
}

func newUpgradeAbandonCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "abandon",
		Short: "End the template upgrade session without landing it",
		Long: `End the open template upgrade session without landing it, per ADR-0398
§7. It removes the upgrade's worktree and its branch, and deletes the
session's state under .flai-cache/upgrade, all but the finished sessions kept
for the record. Main and the main checkout's files are as they were.

It works on the main checkout, from wherever in the repository it runs. With
no session open it exits 1 saying so. It prints what it removed; --json
prints the session it ended.`,
		Example: `  flai upgrade abandon`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := a.sessionRoot("flai upgrade abandon")
			if err != nil {
				return err
			}
			s, err := upgrade.Abandon(a.runner, root)
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(s)
			}
			fmt.Fprintf(a.out, "abandoned the template upgrade %s, started %s by %s\n", sessionVersions(s), s.StartedAt, s.StartedBy)
			fmt.Fprintf(a.out, "removed the branch %s, the worktree %s, and the session's state under %s (finished sessions kept); main is as it was\n", s.Branch, s.Worktree, filepath.Join(root, filepath.FromSlash(upgrade.Dir)))
			return nil
		},
	}
}
