package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// methodMainStatus is the read of what stands in the main checkout's way
// (S-1096, ADR-0429). It takes nothing, asks no remote, and answers a
// MainStatus from the clone alone.
const methodMainStatus = "main.status"

// maxAhead is how many of the commits main lacks main.status lists.
const maxAhead = 50

// MainStatus is main.status's answer: how git stands in the main checkout.
type MainStatus struct {
	// Checked is the branch checked out, "" for none.
	Checked string `json:"checked"`
	// Main is the project's main branch, "" when nothing names one.
	Main string `json:"main"`
	// OnMain says Checked is Main.
	OnMain bool `json:"on_main"`
	// Rebase and Merge say one waits in the main checkout to be finished.
	Rebase bool `json:"rebase"`
	Merge  bool `json:"merge"`
	// Ahead are the commits checked out that Main lacks, newest first and at
	// most maxAhead of them, AheadCount how many there are, and AheadWip
	// whether any of them changes a file under the wip folder.
	Ahead      []MainCommit `json:"ahead"`
	AheadCount int          `json:"ahead_count"`
	AheadWip   bool         `json:"ahead_wip"`
	// FastForward says Main can be brought to them as they are, since it has
	// no commit they lack.
	FastForward bool `json:"fast_forward"`
	// AheadKept says a branch or a tag holds them, so that leaving them loses
	// none; a detached HEAD's may be on neither.
	AheadKept bool `json:"ahead_kept"`
	// AheadStory is a story's branch, here or as the clone last saw it at a
	// remote, that holds any of them, "" for none. Main takes none of them
	// then, since a story's commits reach it by the story's acceptance.
	AheadStory string `json:"ahead_story"`
	// behind is how many commits Main has that the commit checked out lacks.
	behind int
	// Actions are the buttons that put the main checkout back on Main.
	Actions []ServedAction `json:"actions"`
	// Remote is the remote publishes go to, nil when there is none.
	Remote *MainRemote `json:"remote"`
	// Stashes are those main.stash made, newest first.
	Stashes []MainStashed `json:"stashes"`
	// Branches are the branches the clone knows on origin of stories that are
	// done or cancelled.
	Branches []OriginBranch `json:"branches"`
}

// MainCommit is one commit the checked-out branch has and main lacks.
type MainCommit struct {
	Commit  string `json:"commit"`
	Subject string `json:"subject"`
	// Wip says it changes a file under the project's wip folder.
	Wip bool `json:"wip"`
}

// MainRemote is the project's remote, its URL without any credential.
type MainRemote struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// MainStashed is a stash main.stash made, read back from its name.
type MainStashed struct {
	Stash  string   `json:"stash"`
	Commit string   `json:"commit"`
	Hold   string   `json:"hold"`
	Story  string   `json:"story,omitempty"`
	At     string   `json:"at"`
	Paths  []string `json:"paths"`
	// Actions are the button that restores it.
	Actions []ServedAction `json:"actions"`
}

// OriginBranch is a finished story's branch as the clone last saw it on origin.
type OriginBranch struct {
	Story  string `json:"story"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Branch string `json:"branch"`
	Commit string `json:"commit"`
	// Actions are the button that deletes it from origin.
	Actions []ServedAction `json:"actions"`
}

// readMainStatus reads main.status's answer for repo's main checkout at root
// through r. A git command that fails is the error, never an empty answer.
func readMainStatus(r execx.Runner, root string, repo *workitem.Repo) (MainStatus, error) {
	st, err := readCheckout(r, root, repo.Manifest)
	if err != nil {
		return MainStatus{}, err
	}
	if st.Remote, err = readMainRemote(r, root); err != nil {
		return MainStatus{}, err
	}
	if st.Stashes, err = readMainStashes(r, root); err != nil {
		return MainStatus{}, err
	}
	if st.Branches, err = finishedOnOrigin(r, root, repo); err != nil {
		return MainStatus{}, err
	}
	return st, nil
}

// readCheckout reads the part of main.status's answer on the branch checked
// out at root, whose manifest is m: which it is, which is main, what waits,
// and the commits main lacks.
func readCheckout(r execx.Runner, root string, m manifest.Manifest) (MainStatus, error) {
	p, err := storygit.ReadProjectMain(r, root)
	if err != nil {
		return MainStatus{}, errors.New(withoutCredentials(hostRelative(root, err.Error())))
	}
	st := MainStatus{Checked: p.Checked, Main: p.Main, OnMain: p.Checked != "" && p.Checked == p.Main,
		Rebase: storygit.RebaseInProgress(r, root), Merge: mergeInProgress(r, root), Ahead: []MainCommit{}}
	if !st.OnMain && st.Main != "" {
		err = st.readAhead(r, root, strings.TrimSuffix(m.Layout["wip"], "/"))
	}
	return st, err
}

// serve gives st its buttons, served by host for the project at root.
func (st *MainStatus) serve(host Host, root string) {
	st.Actions = serveActions(host, root, st.backOnMain())
	for i, s := range st.Stashes {
		st.Stashes[i].Actions = serveActions(host, root, []actions.Action{actions.RestoreStash(s.Stash, s.Commit)})
	}
	for i, b := range st.Branches {
		st.Branches[i].Actions = serveActions(host, root, []actions.Action{actions.DeleteOriginBranch(b.Story, b.Commit)})
	}
}

// mainRead is git's answer in the main checkout at root, or an error that
// says what could not be read.
func mainRead(r execx.Runner, root, what string, args ...string) (string, error) {
	out, err := r.Run(root, "git", append([]string{"-c", "core.quotePath=false"}, args...)...)
	if err != nil {
		return "", fmt.Errorf("git could not read %s: %s", what, hostRelative(root, gitSaid(out, err)))
	}
	return out, nil
}

// aheadMark begins each commit of readAhead's log.
const aheadMark = "\x01"

// readAhead fills in the commits checked out at root that st's main lacks,
// and whether main can be fast-forwarded to them. wip is the wip folder.
func (st *MainStatus) readAhead(r execx.Runner, root, wip string) error {
	main := "refs/heads/" + st.Main
	out, err := mainRead(r, root, "the commits "+st.Main+" lacks", "log", "--diff-merges=first-parent", "--no-renames", "--name-only", "--format=%x01%H%x00%P%x00%s", main+"..HEAD")
	if err != nil {
		return err
	}
	parents := map[string][]string{}
	for _, entry := range strings.Split(out, aheadMark) {
		lines := outLines(entry)
		if len(lines) == 0 {
			continue
		}
		c := MainCommit{}
		commit, rest, _ := strings.Cut(lines[0], "\x00")
		from, subject, _ := strings.Cut(rest, "\x00")
		c.Commit, c.Subject, parents[commit] = commit, subject, strings.Fields(from)
		c.Wip = wip != "" && slices.ContainsFunc(lines[1:], func(p string) bool { return strings.HasPrefix(p, wip+"/") })
		st.AheadCount++
		st.AheadWip = st.AheadWip || c.Wip
		if len(st.Ahead) < maxAhead {
			st.Ahead = append(st.Ahead, c)
		}
	}
	lacks, err := mainRead(r, root, "the commits only "+st.Main+" has", "rev-list", "--count", "HEAD.."+main)
	if err != nil {
		return err
	}
	if st.behind, err = strconv.Atoi(strings.TrimSpace(lacks)); err != nil {
		return fmt.Errorf("git could not count the commits only %s has: it answered %q", st.Main, lacks)
	}
	st.FastForward = st.behind == 0
	if st.AheadKept = st.Checked != ""; !st.AheadKept {
		held, err := mainRead(r, root, "the branches that hold the commits checked out", "for-each-ref", "--contains=HEAD", "--count=1", "--format=%(refname)", "refs/heads", "refs/remotes", "refs/tags")
		if err != nil {
			return err
		}
		st.AheadKept = len(outLines(held)) > 0
	}
	st.AheadStory, err = storyHolding(r, root, st.Checked, parents)
	return err
}

// storyHolding is a story's branch that holds any of the commits main lacks,
// whose parents are ahead's values: checked when it does, else the first here,
// else the first the clone at root knows at a remote, "" for none. A branch
// that holds one of them holds the first of them it was made from too, so only
// the commits with no parent among them are looked for.
func storyHolding(r execx.Runner, root, checked string, ahead map[string][]string) (string, error) {
	if len(ahead) == 0 {
		return "", nil
	}
	args := []string{"for-each-ref", "--format=%(refname)"}
	for commit, parents := range ahead {
		if !slices.ContainsFunc(parents, func(p string) bool { _, ok := ahead[p]; return ok }) {
			args = append(args, "--contains="+commit)
		}
	}
	out, err := mainRead(r, root, "the stories' branches that hold the commits checked out", append(args, "refs/heads/story", "refs/remotes")...)
	if err != nil {
		return "", err
	}
	held := ""
	for _, ref := range outLines(out) {
		branch, here := strings.CutPrefix(ref, "refs/heads/")
		if !here {
			branch = strings.TrimPrefix(ref, "refs/remotes/")
		}
		if !storysBranch(branch, here) {
			continue
		}
		if here && branch == checked {
			return branch, nil
		}
		if held == "" {
			held = branch
		}
	}
	return held, nil
}

// storysBranch reports whether branch is a story's, story/S-nnnn, which
// follows the remote's name unless the branch is here.
func storysBranch(branch string, here bool) bool {
	i := strings.LastIndex("/"+branch, "/story/")
	return i >= 0 && (i == 0) == here && needStory(branch[i+len("story/"):]) == nil
}

// readMainRemote is the remote a publish from the clone at root goes to, nil
// when it has none.
func readMainRemote(r execx.Runner, root string) (*MainRemote, error) {
	names, err := mainRead(r, root, "the remotes", "remote")
	if err != nil {
		return nil, err
	}
	if len(outLines(names)) == 0 {
		return nil, nil
	}
	name, _, _ := release.Tracked(r, root)
	if name == "" {
		return nil, nil
	}
	at, err := mainRead(r, root, "the URL of "+name, "remote", "get-url", name)
	if err != nil {
		return nil, err
	}
	return &MainRemote{Name: name, URL: shownURL(strings.TrimSpace(at))}, nil
}

// shownURL is a remote's URL with what could be a credential left out: the
// user and password of a URL, except the user of an ssh one, which names no
// secret, and its query. A path, and the user@host:path form, hold none.
func shownURL(raw string) string {
	if !strings.Contains(raw, "://") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return withoutCredentials(raw)
	}
	if u.Scheme == "ssh" && u.User != nil {
		u.User = url.User(u.User.Username())
	} else {
		u.User = nil
	}
	u.RawQuery, u.Fragment = "", ""
	return u.String()
}

// mainStashSubject is the reflog subject of a stash main.stash made, as
// stashName names it: its hold, its story when it has one, and its time.
var mainStashSubject = regexp.MustCompile(`^On [^:]+: (flai: ([a-z][a-z0-9_]*) hold(?: for (S-\d+))? at (\S+))$`)

// readMainStashes are the stashes of the clone at root that main.stash made,
// newest first; any other is the operator's own and is left out.
func readMainStashes(r execx.Runner, root string) ([]MainStashed, error) {
	list, err := mainRead(r, root, "the stashes", "stash", "list", "--format=%H%x00%gs")
	if err != nil {
		return nil, err
	}
	stashes := []MainStashed{}
	for _, l := range outLines(list) {
		commit, subject, _ := strings.Cut(l, "\x00")
		m := mainStashSubject.FindStringSubmatch(strings.TrimSpace(subject))
		if m == nil {
			continue
		}
		if _, err := time.Parse(time.RFC3339, m[4]); err != nil {
			continue
		}
		paths, err := mainRead(r, root, "the stash "+m[1], "stash", "show", "--include-untracked", "--no-renames", "--name-only", commit)
		if err != nil {
			return nil, err
		}
		s := MainStashed{Stash: m[1], Commit: commit, Hold: m[2], Story: m[3], At: m[4], Paths: outLines(paths)}
		slices.Sort(s.Paths)
		stashes = append(stashes, s)
	}
	return stashes, nil
}

// finishedOnOrigin are the branches the clone at root knows on origin whose
// story in repo is done or cancelled.
func finishedOnOrigin(r execx.Runner, root string, repo *workitem.Repo) ([]OriginBranch, error) {
	refs, err := mainRead(r, root, "the branches on origin", "for-each-ref", "--format=%(objectname) %(refname:lstrip=3)", "refs/remotes/origin/story")
	if err != nil {
		return nil, err
	}
	branches := []OriginBranch{}
	for _, l := range outLines(refs) {
		commit, branch, _ := strings.Cut(l, " ")
		id := strings.TrimPrefix(branch, "story/")
		if needStory(id) != nil {
			continue
		}
		it, err := repo.Get(id)
		if errors.Is(err, workitem.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if it.Closed() {
			branches = append(branches, OriginBranch{Story: it.ID, Title: it.Title, State: it.Status, Branch: branch, Commit: commit})
		}
	}
	return branches, nil
}

// mainStatusRead is main.status, its buttons served by host.
func mainStatusRead(host Host) channel.Method {
	return func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
		if _, e := decode[struct{}](raw); e != nil {
			return nil, e
		}
		return answer(ctx, p, methodMainStatus, func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
			st, err := readMainStatus(r, p.Root, repo)
			if err != nil {
				return nil, err
			}
			st.serve(host, p.Root)
			return st, nil
		})
	}
}
