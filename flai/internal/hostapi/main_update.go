package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// main.update (S-1096, ADR-0429) takes what the remote has and this clone
// lacks, so that a publish the remote's commits or release tags stopped can go
// on: it fetches the remote the main checkout's branch tracks, with its tags,
// and merges that branch into main. It takes nothing but request_id and
// answers a MainUpdate. The merge is made in a scratch worktree first, and the
// main checkout is brought to it by a fast-forward alone, which keeps
// uncommitted files. It never rebases, resets, or forces. Every refusal is
// Refused with a MainUpdateRefusal and leaves the main checkout's branch and
// files as they were. It is under the push host action, since it serves a
// publish.
const methodMainUpdate = "main.update"

// MainUpdate is main.update's answer.
type MainUpdate struct {
	// Upstream is the remote-tracking branch merged, such as origin/main.
	Upstream string `json:"upstream"`
	// Branch is the project's main branch, which took it.
	Branch string `json:"branch"`
	// Commits is how many commits of Upstream main took, 0 when it had them all.
	Commits int `json:"commits"`
	// Tags are the release tags fetched that this clone lacked.
	Tags []string `json:"tags"`
	// Kept are the tags of this clone that the remote has at another commit,
	// which nothing replaces.
	Kept []string `json:"kept"`
	// Head is main's commit afterwards.
	Head string `json:"head"`
}

// MainUpdateRefusal is the data of main.update's refusal: why main took
// nothing, the paths in the way, and the button that clears them.
type MainUpdateRefusal struct {
	// Reason is one of the MainUpdate* reasons.
	Reason  string           `json:"reason"`
	Paths   []string         `json:"paths,omitempty"`
	Actions []actions.Action `json:"actions,omitempty"`
}

// Why main.update changed nothing.
const (
	MainUpdateConflict    = "conflict"    // the remote's commits conflict with main's
	MainUpdateOffMain     = "off_main"    // the main checkout is on another branch, or on none
	MainUpdateRebase      = "rebase"      // the main checkout is mid-rebase
	MainUpdateMerge       = "merge"       // the main checkout is mid-merge
	MainUpdateUncommitted = "uncommitted" // the merge would overwrite uncommitted files
	MainUpdateNoRemote    = "no_remote"   // the project has no remote
	MainUpdateFetch       = "fetch"       // the remote could not be fetched from
	MainUpdateMoved       = "moved"       // main kept moving while the merge was tried
)

// mainFetchTimeout bounds how long a write waits for the remote. A git that
// has not answered by then is left to finish on its own.
var mainFetchTimeout = 2 * time.Minute

// mainUpdateTries is how often main.update makes the merge anew because main
// moved between the trial and the fast-forward.
const mainUpdateTries = 2

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return mainUpdateSpecs(git) })
}

// mainUpdateSpecs are main.update's table, with git from git.
func mainUpdateSpecs(git gitFor) map[string]spec {
	return map[string]spec{
		methodMainUpdate: {
			action:   ActionPush,
			describe: describeMainUpdate,
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				_, e := decode[struct{}](raw)
				return nil, "", e
			},
			do: func(ctx context.Context, _ Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
				return updateMain(git(ctx), p.Root)
			},
		},
	}
}

// updateMain merges into the main checkout at root, through r, what its
// remote's branch has and main lacks, refusing as main.update does.
func updateMain(r execx.Runner, root string) (any, *channel.Error) {
	if _, e := onMainForUpdate(r, root); e != nil {
		return nil, e
	}
	remote, upstream, _ := release.Tracked(r, root)
	if remote == "" {
		return nil, mainUpdateRefused(MainUpdateNoRemote, nil, "nothing was changed: the project has no remote to take commits from")
	}
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return nil, failed(errors.New(hostRelative(root, err.Error())))
	}
	had, err := releaseTags(r, root, m)
	if err != nil {
		return nil, mainGitFailed(root, "list the release tags", err)
	}
	kept, err := fetchAll(r, root, remote)
	if err != nil {
		return nil, mainUpdateRefused(MainUpdateFetch, nil, fmt.Sprintf("nothing was changed: %s could not be fetched from (%s); once it can be, take the remote's commits again", remote, hostRelative(root, err.Error())))
	}
	// what the remote was last asked is out of date from here, whatever follows
	defer release.ForgetRemote(root)
	have, err := releaseTags(r, root, m)
	if err != nil {
		return nil, mainGitFailed(root, "list the release tags", err)
	}
	took := MainUpdate{Upstream: upstream, Kept: kept, Tags: slices.DeleteFunc(have, func(t string) bool { return slices.Contains(had, t) })}
	for range mainUpdateTries {
		moved, e := mergeUpstream(r, root, &took)
		if e != nil {
			return nil, e
		}
		if !moved {
			workitem.ItemsChanged(root)
			return written(took)
		}
	}
	return nil, mainUpdateRefused(MainUpdateMoved, nil, fmt.Sprintf("nothing was changed: %s moved each time while the merge of %s was tried apart from it; take the remote's commits again", took.Branch, upstream))
}

// mergeUpstream merges took's upstream into main at root and writes in took
// what main took. It answers moved, changing nothing, when main moved between
// the trial and the fast-forward.
func mergeUpstream(r execx.Runner, root string, took *MainUpdate) (moved bool, e *channel.Error) {
	main, e := onMainForUpdate(r, root)
	if e != nil {
		return false, e
	}
	took.Branch = main
	head, err := commitAt(r, root, "HEAD")
	if err != nil {
		return false, mainGitFailed(root, "read "+main+"'s head", err)
	}
	took.Head = head
	theirs, ok := headOf(r, root, took.Upstream)
	if !ok {
		return false, nil // the remote has no such branch yet, so no commit to take
	}
	count, err := r.Run(root, "git", "rev-list", "--count", head+".."+theirs)
	if err != nil {
		return false, mainGitFailed(root, "count the commits of "+took.Upstream+" that "+main+" lacks", err)
	}
	if took.Commits, err = strconv.Atoi(strings.TrimSpace(count)); err != nil {
		return false, mainGitFailed(root, "count the commits of "+took.Upstream+" that "+main+" lacks", err)
	}
	if took.Commits == 0 {
		return false, nil
	}
	merged, e := tryMerge(r, root, main, head, took.Upstream, theirs)
	if e != nil {
		return false, e
	}
	dirty, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return false, failed(errors.New(hostRelative(root, err.Error())))
	}
	inTheWay, err := storygit.ChangedAmong(r, root, head, merged, dirty)
	if err != nil {
		return false, failed(errors.New(hostRelative(root, err.Error())))
	}
	if len(inTheWay) > 0 {
		return false, mainUpdateRefused(MainUpdateUncommitted, inTheWay, fmt.Sprintf("nothing was changed: taking %s would overwrite %s, which the main checkout has not committed. The button %s keeps them in a stash, after which the commits can be taken; committing them does the same", took.Upstream, workitem.Shorten(inTheWay, 10), actions.SetChangesAsideLabel),
			actions.SetChangesAside(actions.HoldMainUpdate, "", inTheWay))
	}
	if out, err := r.Run(root, "git", "merge", "--ff-only", "--no-autostash", "--no-overwrite-ignore", "--quiet", merged); err != nil {
		if now, rerr := commitAt(r, root, "HEAD"); rerr == nil && now != head {
			return true, nil
		}
		return false, mainGitFailed(root, "bring "+main+" to the merge of "+took.Upstream, errors.New(gitSaid(out, err)))
	}
	took.Head = merged
	return false, nil
}

// tryMerge merges the commit theirs, upstream's, into head, main's, in a
// scratch worktree, and answers the commit that has both: theirs itself when
// main has nothing it lacks. A conflict is refused, naming the paths.
func tryMerge(r execx.Runner, root, main, head, upstream, theirs string) (string, *channel.Error) {
	var merged string
	e := inScratch(r, root, "main-update-", head, func(dir string) *channel.Error {
		out, err := r.Run(dir, "git", "merge", "--no-edit", "--quiet", "-m", fmt.Sprintf("chore: merge %s into %s", upstream, main), theirs)
		if err != nil {
			if paths := unmerged(r, dir); len(paths) > 0 {
				return mainUpdateRefused(MainUpdateConflict, paths, fmt.Sprintf("nothing was changed: the commits of %s conflict with %s's in %s. No button settles that merge: in a shell on the host, run git merge %s in the main checkout, resolve the files, and commit", upstream, main, workitem.Shorten(paths, 10), upstream))
			}
			return mainGitFailed(root, "merge "+upstream+" into "+main+" in a scratch worktree", errors.New(gitSaid(out, err)))
		}
		if merged, err = commitAt(r, dir, "HEAD"); err != nil {
			return mainGitFailed(root, "read the merge of "+upstream+" into "+main, err)
		}
		return nil
	})
	return merged, e
}

// onMainForUpdate is the project's main branch when the main checkout at root
// is on it with no rebase or merge waiting, and main.update's refusal when not.
func onMainForUpdate(r execx.Runner, root string) (string, *channel.Error) {
	if storygit.RebaseInProgress(r, root) {
		return "", mainUpdateRefused(MainUpdateRebase, nil, "nothing was changed: the main checkout is mid-rebase; finish or abandon the rebase there, then take the remote's commits")
	}
	if mergeInProgress(r, root) {
		return "", mainUpdateRefused(MainUpdateMerge, nil, "nothing was changed: the main checkout is mid-merge; finish or abandon the merge there, then take the remote's commits")
	}
	main, err := storygit.RequireOnMain(r, root)
	var off *storygit.OffMainError
	if errors.As(err, &off) {
		return "", mainUpdateRefused(MainUpdateOffMain, nil, "nothing was changed: "+offMain(off.ProjectMain)+"; put it back on the main branch on the page "+actions.MainCheckoutPage+", then take the remote's commits")
	}
	if err != nil {
		return "", failed(errors.New(hostRelative(root, err.Error())))
	}
	return main, nil
}

// offMain says which branch a main checkout off main is on, and which is main.
func offMain(p storygit.ProjectMain) string {
	at := "the branch " + p.Checked
	if p.Checked == "" {
		at = "no branch"
	}
	if p.Main == "" {
		return "the main checkout is on " + at + ", and no branch main or master is there"
	}
	return "the main checkout is on " + at + ", not on the project's main branch " + p.Main
}

// clashingTag is git fetch's line for a tag of the clone that the remote has at
// another commit. git keeps the clone's and fetches the rest, and fails.
var clashingTag = regexp.MustCompile(`^\s*! \[rejected\]\s+(\S+)\s+-> .*would clobber existing tag`)

// fetchAll fetches remote's branches and tags into the clone at root, and
// answers the tags of the clone it kept, since the remote has them at another
// commit. That alone is no failure: it holds back no commit and no other tag.
func fetchAll(r execx.Runner, root, remote string) ([]string, error) {
	out, err := remoteGit(r, root, "fetch", "--tags", remote)
	kept := []string{}
	if err == nil {
		return kept, nil
	}
	for _, l := range outLines(out) {
		if m := clashingTag.FindStringSubmatch(l); m != nil {
			kept = append(kept, m[1])
		} else if strings.Contains(l, "! [") || strings.Contains(l, "fatal: ") || strings.Contains(l, "error: ") {
			return nil, err
		}
	}
	if len(kept) == 0 {
		return nil, err
	}
	return kept, nil
}

// inScratch runs do in a scratch worktree of the repository at root, checked
// out detached at commit in a new folder under .flai-cache named from prefix,
// and removes it afterwards.
func inScratch(r execx.Runner, root, prefix, commit string, do func(dir string) *channel.Error) *channel.Error {
	cache := filepath.Join(root, ".flai-cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return failed(errors.New(hostRelative(root, err.Error())))
	}
	tmp, err := os.MkdirTemp(cache, prefix)
	if err != nil {
		return failed(errors.New(hostRelative(root, err.Error())))
	}
	dir := filepath.Join(tmp, "worktree")
	defer func() {
		// a worktree that could not be removed goes with its folder, and
		// git forgets it as it prunes
		_, _ = r.Run(root, "git", "worktree", "remove", "--force", dir)
		_ = os.RemoveAll(tmp)
		_, _ = r.Run(root, "git", "worktree", "prune")
	}()
	if out, err := r.Run(root, "git", "worktree", "add", "--quiet", "--detach", dir, commit); err != nil {
		return mainGitFailed(root, "make a scratch worktree", errors.New(gitSaid(out, err)))
	}
	return do(dir)
}

// unmerged are the paths in conflict in the checkout at dir, sorted.
func unmerged(r execx.Runner, dir string) []string {
	out, err := r.Run(dir, "git", "-c", "core.quotePath=false", "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil
	}
	return outLines(out)
}

// commitAt is the commit ref names in the checkout at dir.
func commitAt(r execx.Runner, dir, ref string) (string, error) {
	out, err := r.Run(dir, "git", "rev-parse", "--quiet", "--verify", ref+"^{commit}")
	return strings.TrimSpace(out), err
}

// headOf is the commit the remote-tracking branch upstream is at in the clone
// at root, and false when the clone knows no such branch.
func headOf(r execx.Runner, root, upstream string) (string, bool) {
	commit, err := commitAt(r, root, "refs/remotes/"+upstream)
	return commit, err == nil
}

// releaseTags are the tags of the clone at root that flai release made, by m.
func releaseTags(r execx.Runner, root string, m manifest.Manifest) ([]string, error) {
	out, err := r.Run(root, "git", "tag", "--list")
	if err != nil {
		return nil, err
	}
	tags := []string{}
	for _, tag := range outLines(out) {
		if release.IsReleaseTag(m, tag) {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

// outLines are the lines of out that are not empty.
func outLines(out string) []string {
	return slices.DeleteFunc(strings.Split(out, "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
}

// urlCredentials are a name and a password, or either, given in a URL, up to
// its last @, and urlQuery what follows its path, which may hold a token.
var (
	urlCredentials = regexp.MustCompile(`(://)[^/\s]*@`)
	urlQuery       = regexp.MustCompile(`(://[^\s'"?#]*)[?#][^\s'"]*`)
)

// withoutCredentials is s with the credentials of each URL in it left out.
func withoutCredentials(s string) string {
	return urlQuery.ReplaceAllString(urlCredentials.ReplaceAllString(s, "$1"), "$1")
}

// gitSaid is the line of out, a failed git's output, that says what went
// wrong, else out's first line, else err; with no credentials of a URL.
func gitSaid(out string, err error) string {
	said := outLines(out)
	if len(said) == 0 {
		return withoutCredentials(err.Error())
	}
	for _, mark := range []string{"fatal: ", "error: ", "[rejected]"} {
		if i := slices.IndexFunc(said, func(l string) bool { return strings.Contains(l, mark) }); i >= 0 {
			return withoutCredentials(strings.TrimSpace(strings.TrimPrefix(said[i], mark)))
		}
	}
	return withoutCredentials(strings.TrimSpace(said[0]))
}

// mainGitFailed is the failure of a step of git in the main checkout at root.
func mainGitFailed(root, step string, err error) *channel.Error {
	return failed(fmt.Errorf("git could not %s: %s", step, withoutCredentials(hostRelative(root, err.Error()))))
}

// mainUpdateRefused is main.update's refusal for reason, naming paths.
func mainUpdateRefused(reason string, paths []string, msg string, acts ...actions.Action) *channel.Error {
	return &channel.Error{Code: Refused, Message: msg, Data: MainUpdateRefusal{Reason: reason, Paths: paths, Actions: acts}}
}

// describeMainUpdate says for the journal, and the run record, what main took.
func describeMainUpdate(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return describe(res, err)
	}
	w, _ := res.(Written)
	var a MainUpdate
	_ = json.Unmarshal(w.Data, &a)
	var took []string
	if a.Commits > 0 {
		took = append(took, fmt.Sprintf("%d %s of %s", a.Commits, plural(a.Commits, "commit"), a.Upstream))
	}
	if len(a.Tags) > 0 {
		took = append(took, plural(len(a.Tags), "the release tag")+" "+strings.Join(a.Tags, ", "))
	}
	detail = "Took " + strings.Join(took, " and ")
	if len(took) == 0 {
		detail = "Nothing to take: " + a.Branch + " has all of " + a.Upstream
	}
	if len(a.Kept) > 0 {
		detail += fmt.Sprintf(". Kept %s %s, which the remote has at another commit", plural(len(a.Kept), "this clone's tag"), strings.Join(a.Kept, ", "))
	}
	return "done", detail
}

// plural is noun for n of them.
func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}
