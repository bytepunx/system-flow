package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// forge.branch_delete (S-1096, ADR-0429) deletes from origin the branch of the
// story id, story/S-nnnn and no other, while it is at commit, the one the
// operator was shown: the push has a lease on it, so a branch someone pushed
// to since is kept. The story is done or cancelled, or open with commits on
// origin's branch that its local branch lacks, which flai's push will not go
// over. It answers an OriginBranchDeleted; a branch origin no longer has is an
// answer too, and the clone forgets it. It is under the forge host action.
const methodForgeBranchDelete = "forge.branch_delete"

// OriginBranchDeleted is forge.branch_delete's answer.
type OriginBranchDeleted struct {
	Story  string `json:"story"`
	Branch string `json:"branch"`
	Commit string `json:"commit"`
	// Gone says origin had no such branch any more.
	Gone bool `json:"gone"`
}

// OriginBranchRefusal is the data of forge.branch_delete's refusal.
type OriginBranchRefusal struct {
	// Reason is one of the OriginBranch* reasons.
	Reason string `json:"reason"`
	// Commit is where the branch is on origin, when it moved.
	Commit string `json:"commit,omitempty"`
}

// Why forge.branch_delete deleted nothing.
const (
	OriginBranchNoRemote = "no_remote" // the project has no origin
	OriginBranchFetch    = "fetch"     // origin could not be asked
	OriginBranchMoved    = "moved"     // the branch is at another commit than the one shown
	OriginBranchOpen     = "open"      // the story is open, and its branch there holds nothing its own lacks
	OriginBranchPush     = "push"      // origin refused the deletion
	OriginBranchAsked    = "asked"     // origin did not answer the deletion in time, so it may have been made
)

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return forgeBranchSpecs(git) })
}

// forgeBranchSpecs are forge.branch_delete's table, with git from git.
func forgeBranchSpecs(git gitFor) map[string]spec {
	return map[string]spec{
		methodForgeBranchDelete: {
			action:   ActionForge,
			describe: describeForgeBranch,
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				in, e := forgeBranchParams(raw)
				return []string{in.ID, in.Commit}, "", e
			},
			do: func(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
				in, e := forgeBranchParams(raw)
				if e != nil {
					return nil, e
				}
				return deleteOnOrigin(git(ctx), p.Root, in)
			},
		},
	}
}

// forgeBranchAsk is what forge.branch_delete's params ask for.
type forgeBranchAsk struct {
	ID     string `json:"id"`
	Commit string `json:"commit"`
}

// wholeCommit is a commit's whole name, which a lease needs.
var wholeCommit = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

func forgeBranchParams(raw json.RawMessage) (forgeBranchAsk, *channel.Error) {
	in, e := decode[forgeBranchAsk](raw)
	if e != nil {
		return in, e
	}
	if e := needStory(in.ID); e != nil {
		return in, e
	}
	if !wholeCommit.MatchString(in.Commit) {
		return in, bad("commit is the whole name of the commit the branch was shown at, in hex: %q is not one", in.Commit)
	}
	return in, nil
}

// deleteOnOrigin deletes in's branch from the origin of the clone at root,
// refusing as forge.branch_delete does.
func deleteOnOrigin(r execx.Runner, root string, in forgeBranchAsk) (any, *channel.Error) {
	repo, err := openRepo(root)
	if err != nil {
		return nil, failed(err)
	}
	it, err := repo.Get(in.ID)
	if errors.Is(err, workitem.ErrNotFound) {
		return nil, &channel.Error{Code: NotFound, Message: err.Error()}
	}
	if err != nil {
		return nil, failed(err)
	}
	branch := storygit.Branch(it.ID)
	ref := "refs/heads/" + branch
	if _, err := r.Run(root, "git", "remote", "get-url", "origin"); err != nil {
		return nil, originBranchRefused(OriginBranchNoRemote, "", "the project has no origin to delete "+branch+" from")
	}
	at, e := originHead(r, root, ref)
	if e != nil {
		return nil, e
	}
	answer := OriginBranchDeleted{Story: it.ID, Branch: branch, Commit: in.Commit}
	switch {
	case at == "":
		answer.Gone = true
		forgetOriginBranch(r, root, branch)
		return written(answer)
	case at != in.Commit:
		return nil, originBranchMoved(r, root, branch, in.Commit, at)
	case it.Closed():
	default:
		if why := whyKept(r, root, ref, at); why != "" {
			return nil, originBranchRefused(OriginBranchOpen, "", fmt.Sprintf("%s is %s, and %s; it can go once the story is accepted or cancelled", it.ID, it.Status, why))
		}
	}
	if _, err := remoteGit(r, root, "push", "--quiet", "--force-with-lease="+ref+":"+in.Commit, "origin", ":"+ref); err != nil {
		now, e := originHead(r, root, ref)
		switch {
		case e == nil && now == "":
			answer.Gone = true
			forgetOriginBranch(r, root, branch)
			return written(answer)
		case e == nil && now != in.Commit:
			return nil, originBranchMoved(r, root, branch, in.Commit, now)
		case errors.Is(err, errNoAnswer):
			return nil, &channel.Error{Code: Refused, Message: fmt.Sprintf("whether origin deleted %s is not known: %v, and it may still do it; look again before you delete it", branch, err), Data: OriginBranchRefusal{Reason: OriginBranchAsked}}
		}
		return nil, originBranchRefused(OriginBranchPush, "", fmt.Sprintf("origin did not delete %s (%s); give the host's git credentials the right to push there, then delete it again", branch, hostRelative(root, err.Error())))
	}
	forgetOriginBranch(r, root, branch)
	return written(answer)
}

// originHead is the commit ref is at on origin, "" when origin has none.
func originHead(r execx.Runner, root, ref string) (string, *channel.Error) {
	out, err := remoteGit(r, root, "ls-remote", "origin", ref)
	if err != nil {
		return "", originBranchRefused(OriginBranchFetch, "", fmt.Sprintf("origin could not be asked for its branch (%s); delete it once it can be", hostRelative(root, err.Error())))
	}
	for _, l := range outLines(out) {
		if commit, name, ok := strings.Cut(l, "\t"); ok && name == ref {
			return commit, nil
		}
	}
	return "", nil
}

// whyKept is why an open story's branch at the commit at stays on origin: the
// story branch ref here has that commit, or there is none here, so origin's
// may be the only one. "" says origin holds commits the branch here lacks.
func whyKept(r execx.Runner, root, ref, at string) string {
	if _, err := commitAt(r, root, ref); err != nil {
		return "the story has no branch here, so origin's may be the only one"
	}
	if _, err := r.Run(root, "git", "merge-base", "--is-ancestor", at, ref); err == nil {
		return "origin's branch holds no commit that the story's own here lacks, so it is in nothing's way"
	}
	return ""
}

// forgetOriginBranch drops the clone's record of origin's branch, if it has
// one: git keeps it for a branch deleted elsewhere until it prunes.
func forgetOriginBranch(r execx.Runner, root, branch string) {
	_, _ = r.Run(root, "git", "update-ref", "-d", "refs/remotes/origin/"+branch)
}

// originBranchMoved refuses a branch shown at commit and now at at, and brings
// the clone's record of it up to date, so that main.status shows it at at.
func originBranchMoved(r execx.Runner, root, branch, commit, at string) *channel.Error {
	_, _ = remoteGit(r, root, "fetch", "--quiet", "--no-tags", "origin", "+refs/heads/"+branch+":refs/remotes/origin/"+branch)
	return originBranchRefused(OriginBranchMoved, at, fmt.Sprintf("origin's %s was shown at %s and is at %s now, so someone pushed to it since; look at what it holds before you delete it", branch, shortCommit(commit), shortCommit(at)))
}

// originBranchRefused is forge.branch_delete's refusal for reason.
func originBranchRefused(reason, commit, msg string) *channel.Error {
	return &channel.Error{Code: Refused, Message: "nothing was deleted: " + msg, Data: OriginBranchRefusal{Reason: reason, Commit: commit}}
}

// describeForgeBranch says for the journal, and the run record, what was
// deleted.
func describeForgeBranch(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return describe(res, err)
	}
	w, _ := res.(Written)
	var a OriginBranchDeleted
	_ = json.Unmarshal(w.Data, &a)
	if a.Gone {
		return "done", "Origin has no " + a.Branch + " any more"
	}
	return "done", "Deleted " + a.Branch + " on origin, at " + shortCommit(a.Commit)
}
