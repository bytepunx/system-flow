package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// main.switch (S-1096, ADR-0429) puts a main checkout left on another branch,
// or on none, back on the project's main branch. It takes commits, what
// becomes of the commits there that main lacks: take, which fast-forwards main
// to them, or leave, which leaves them on their branch; it is required only
// when there are some. It answers a MainSwitched. It deletes no branch, moves
// main only forward, and never brings a commit a story's branch holds to main,
// which the story's acceptance does. Uncommitted files come along. Every refusal is Refused with
// a MainSwitchRefusal and changes nothing. No host action gates it.
const methodMainSwitch = "main.switch"

// MainSwitched is main.switch's answer.
type MainSwitched struct {
	// From is the branch the main checkout was on, "" for none, and Main the
	// one it is on now.
	From string `json:"from"`
	Main string `json:"main"`
	// Commits is how many commits main lacked, and Taken whether main has
	// them now.
	Commits int  `json:"commits"`
	Taken   bool `json:"taken"`
}

// MainSwitchRefusal is the data of main.switch's refusal: why the main
// checkout stayed where it was, the commits and the paths concerned, and the
// buttons that go on.
type MainSwitchRefusal struct {
	// Reason is one of the MainSwitch* reasons.
	Reason  string           `json:"reason"`
	Paths   []string         `json:"paths,omitempty"`
	Commits []MainCommit     `json:"commits,omitempty"`
	Actions []actions.Action `json:"actions,omitempty"`
}

// Why main.switch changed nothing.
const (
	MainSwitchNoMain      = "no_main"      // nothing names the project's main branch
	MainSwitchCommits     = "commits"      // main lacks commits, and what becomes of them was not said
	MainSwitchDiverged    = "diverged"     // take, and main has commits of its own
	MainSwitchStory       = "story_branch" // take, and a story's branch holds some of the commits
	MainSwitchNoBranch    = "no_branch"    // leave, and no branch or tag holds the commits
	MainSwitchUncommitted = "uncommitted"  // the switch would overwrite uncommitted files
	MainSwitchElsewhere   = "elsewhere"    // main is checked out in another worktree
	MainSwitchRebase      = "rebase"       // the main checkout is mid-rebase
	MainSwitchMerge       = "merge"        // the main checkout is mid-merge
)

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return mainSwitchSpecs(git) })
}

// mainSwitchSpecs are main.switch's table, with git from git.
func mainSwitchSpecs(git gitFor) map[string]spec {
	return map[string]spec{
		methodMainSwitch: {
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				commits, e := mainSwitchAsk(raw)
				return []string{commits}, "", e
			},
			do: func(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
				commits, e := mainSwitchAsk(raw)
				if e != nil {
					return nil, e
				}
				return switchToMain(git(ctx), p.Root, commits)
			},
			ran: mainSwitchRan,
		},
	}
}

// mainSwitchAsk is what main.switch's params say becomes of the commits.
func mainSwitchAsk(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		Commits string `json:"commits"`
	}](raw)
	if e != nil {
		return "", e
	}
	if !slices.Contains([]string{"", actions.TakeCommits, actions.LeaveCommits}, in.Commits) {
		return "", bad("commits is %s, to bring main to the commits it lacks, or %s, to leave them on their branch, not %q", actions.TakeCommits, actions.LeaveCommits, in.Commits)
	}
	return in.Commits, nil
}

// switchToMain puts the main checkout at root back on main through r, doing
// with the commits main lacks what commits says, and refusing as main.switch
// does.
func switchToMain(r execx.Runner, root, commits string) (any, *channel.Error) {
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return nil, failed(errors.New(hostRelative(root, err.Error())))
	}
	st, err := readCheckout(r, root, m)
	if err != nil {
		return nil, failed(err)
	}
	switch {
	case st.Rebase:
		return nil, mainSwitchRefused(MainSwitchRefusal{Reason: MainSwitchRebase}, "the main checkout is mid-rebase; finish or abandon the rebase there, then go back on main")
	case st.Merge:
		return nil, mainSwitchRefused(MainSwitchRefusal{Reason: MainSwitchMerge}, "the main checkout is mid-merge; finish or abandon the merge there, then go back on main")
	case st.OnMain:
		return written(MainSwitched{From: st.Main, Main: st.Main})
	case st.Main == "":
		return nil, mainSwitchRefused(MainSwitchRefusal{Reason: MainSwitchNoMain}, "no branch main or master is there to go back to, and origin's default names none")
	}
	if e := st.mayDo(commits); e != nil {
		return nil, e
	}
	if at, err := checkedOutElsewhere(r, root, st.Main); err != nil {
		return nil, failed(err)
	} else if at != "" {
		return nil, mainSwitchRefused(MainSwitchRefusal{Reason: MainSwitchElsewhere}, fmt.Sprintf("%s is checked out in another worktree, %s, and git keeps a branch in one at a time; put that worktree on another branch, or remove it, then go back on main", st.Main, hostRelative(root, at)))
	}
	take := commits == actions.TakeCommits && st.AheadCount > 0
	if take {
		e := takeToMain(r, root, st)
		if e != nil {
			return nil, e
		}
	} else if e := leaveForMain(r, root, st); e != nil {
		return nil, e
	}
	workitem.ItemsChanged(root)
	return written(MainSwitched{From: st.Checked, Main: st.Main, Commits: st.AheadCount, Taken: take})
}

// mayDo refuses what commits asks to become of the commits st's main lacks
// where it may not, with the buttons that may.
func (st *MainStatus) mayDo(commits string) *channel.Error {
	if st.AheadCount == 0 {
		return nil
	}
	held := fmt.Sprintf("%d %s", st.AheadCount, plural(st.AheadCount, "commit"))
	merge := "leave them on their branch, and merge them there"
	if st.Checked == "" {
		merge = "give them a branch, and merge them there"
	}
	refused := func(reason, msg string) *channel.Error {
		return mainSwitchRefused(MainSwitchRefusal{Reason: reason, Commits: st.Ahead, Actions: st.backOnMain()}, msg)
	}
	switch {
	case commits == "":
		return refused(MainSwitchCommits, fmt.Sprintf("%s has %s that %s lacks (%s), and what becomes of them was not said: take them to main, or leave them where they are", st.where(), held, st.Main, st.subjects()))
	case commits == actions.TakeCommits && st.AheadStory != "" && st.AheadStory == st.Checked:
		return refused(MainSwitchStory, fmt.Sprintf("%s is a story's branch, and a story's commits reach %s only when the story is accepted; leave its %s on the branch", st.Checked, st.Main, held))
	case commits == actions.TakeCommits && st.AheadStory != "":
		leave := "leave them where they are"
		if !st.AheadKept {
			leave = "give them a branch, then go back on " + st.Main
		}
		return refused(MainSwitchStory, fmt.Sprintf("%s has %s that %s lacks (%s), of which the story's branch %s holds at least one, and a story's commits reach %s only when the story is accepted; %s", st.where(), held, st.Main, st.subjects(), st.AheadStory, st.Main, leave))
	case commits == actions.TakeCommits && !st.FastForward:
		return refused(MainSwitchDiverged, fmt.Sprintf("%s has %s that %s lacks (%s), and %s has %d of its own that they lack, so it cannot be brought to them as it is; %s, in a shell on the host", st.where(), held, st.Main, st.subjects(), st.Main, st.behind, merge))
	case commits == actions.LeaveCommits && !st.AheadKept:
		return refused(MainSwitchNoBranch, fmt.Sprintf("no branch or tag holds the %s checked out that %s lacks (%s), so leaving them would lose them", held, st.Main, st.subjects()))
	}
	return nil
}

// where names what is checked out, in words that begin a sentence's clause.
func (st *MainStatus) where() string {
	if st.Checked == "" {
		return "the main checkout, on no branch,"
	}
	return st.Checked
}

// subjects are the subjects of the first of the commits main lacks.
func (st *MainStatus) subjects() string {
	var subjects []string
	for _, c := range st.Ahead {
		subjects = append(subjects, c.Subject)
	}
	return workitem.Shorten(subjects, 5)
}

// backOnMain are the buttons that put the main checkout of st back on main:
// each thing that may become of the commits main lacks, or the switch alone
// when it lacks none; none on main, mid-rebase, or mid-merge.
func (st *MainStatus) backOnMain() []actions.Action {
	if st.OnMain || st.Main == "" || st.Rebase || st.Merge {
		return nil
	}
	if st.AheadCount == 0 {
		return []actions.Action{actions.BackOnMain("", st.Checked, st.Main, 0, false)}
	}
	var acts []actions.Action
	for _, commits := range []string{actions.TakeCommits, actions.LeaveCommits} {
		if commits == actions.TakeCommits && (st.AheadStory != "" || !st.FastForward) || commits == actions.LeaveCommits && !st.AheadKept {
			continue
		}
		acts = append(acts, actions.BackOnMain(commits, st.Checked, st.Main, st.AheadCount, st.AheadWip))
	}
	return acts
}

// takeToMain fast-forwards st's main to the commit checked out at root and
// puts the checkout on it. The two are the same commit by then, so no file of
// the checkout changes. A checkout that is no longer at the commit st was read
// at is refused, since what is there now was not looked at. Each move of main
// names the commit it moves it from, so a main that something else moved
// meanwhile stays where that put it.
func takeToMain(r execx.Runner, root string, st MainStatus) *channel.Error {
	main, step := "refs/heads/"+st.Main, "bring "+st.Main+" to the commits of "+st.where()
	was, err := commitAt(r, root, main)
	if err != nil {
		return mainGitFailed(root, "read "+st.Main, err)
	}
	head, err := commitAt(r, root, "HEAD")
	if err != nil {
		return mainGitFailed(root, "read the main checkout's commit", err)
	}
	if head != st.Ahead[0].Commit {
		return mainGitFailed(root, step, errors.New("something else moved the main checkout to another commit meanwhile"))
	}
	if out, err := r.Run(root, "git", "merge-base", "--is-ancestor", was, head); err != nil {
		return mainGitFailed(root, step+", which moved meanwhile", errors.New(gitSaid(out, err)))
	}
	if out, err := r.Run(root, "git", "update-ref", "-m", methodMainSwitch+": fast-forward", main, head, was); err != nil {
		return mainGitFailed(root, step, errors.New(gitSaid(out, err)))
	}
	if e := goOnMain(r, root, st.Main); e != nil {
		_, _ = r.Run(root, "git", "update-ref", "-m", methodMainSwitch+": not switched", main, was, head)
		return e
	}
	return nil
}

// goOnMain puts the main checkout at root on the branch main with git switch
// and opts. git switch answers with its post-checkout hook's status too, once
// it has switched, so a checkout that is on main is never a failure.
func goOnMain(r execx.Runner, root, main string, opts ...string) *channel.Error {
	args := append([]string{"switch", "--quiet", "--no-guess"}, opts...)
	out, err := r.Run(root, "git", append(args, main)...)
	if err == nil {
		return nil
	}
	if on, serr := r.Run(root, "git", "symbolic-ref", "--quiet", "HEAD"); serr == nil && strings.TrimSpace(on) == "refs/heads/"+main {
		return nil
	}
	return mainGitFailed(root, "put the main checkout on "+main, errors.New(gitSaid(out, err)))
}

// leaveForMain puts the main checkout at root on st's main, refusing when it
// would overwrite uncommitted files.
func leaveForMain(r execx.Runner, root string, st MainStatus) *channel.Error {
	dirty, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return failed(errors.New(hostRelative(root, err.Error())))
	}
	diff, err := mainRead(r, root, "the files that differ on "+st.Main, "diff", "--name-only", "--no-renames", "HEAD", "refs/heads/"+st.Main)
	if err != nil {
		return failed(err)
	}
	differ := outLines(diff)
	inTheWay := slices.DeleteFunc(dirty, func(p string) bool { return !slices.Contains(differ, p) })
	if len(inTheWay) > 0 {
		return mainSwitchRefused(MainSwitchRefusal{Reason: MainSwitchUncommitted, Paths: inTheWay, Actions: []actions.Action{actions.SetChangesAside(actions.HoldMainSwitch, "", inTheWay)}},
			fmt.Sprintf("going back on %s would overwrite %s, which the main checkout has not committed. The button %s keeps them in a stash, after which the checkout can go back; committing them does the same", st.Main, workitem.Shorten(inTheWay, 10), actions.SetChangesAsideLabel))
	}
	return goOnMain(r, root, st.Main, "--no-overwrite-ignore")
}

// checkedOutElsewhere is the folder of the worktree other than the one at root
// that has branch checked out, "" for none. root is not on branch.
func checkedOutElsewhere(r execx.Runner, root, branch string) (string, error) {
	out, err := mainRead(r, root, "the worktrees", "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	at := ""
	for _, l := range outLines(out) {
		if dir, ok := strings.CutPrefix(l, "worktree "); ok {
			at = dir
		}
		if l == "branch refs/heads/"+branch {
			return at, nil
		}
	}
	return "", nil
}

// mainSwitchRefused is main.switch's refusal with data, saying msg.
func mainSwitchRefused(data MainSwitchRefusal, msg string) *channel.Error {
	return &channel.Error{Code: Refused, Message: "nothing was changed: " + msg, Data: data}
}

// mainSwitchRan is main.switch's run detail once it answered res; empty when
// res is not its answer.
func mainSwitchRan(res any) string {
	w, _ := res.(Written)
	var a MainSwitched
	if json.Unmarshal(w.Data, &a) != nil || a.Main == "" {
		return ""
	}
	held := fmt.Sprintf("%d %s", a.Commits, plural(a.Commits, "commit"))
	from := a.From
	if from == "" {
		from = "no branch"
	}
	switch {
	case a.From == a.Main:
		return "The main checkout is on " + a.Main + " already"
	case a.Taken:
		return fmt.Sprintf("The main checkout is on %s, which has the %s checked out before, on %s", a.Main, held, from)
	case a.Commits > 0:
		stay := "stay where they were"
		if a.Commits == 1 {
			stay = "stays where it was"
		}
		return fmt.Sprintf("The main checkout is on %s, and the %s it lacks %s, on %s", a.Main, held, stay, from)
	}
	return "The main checkout is back on " + a.Main
}
