package storygit

import (
	"fmt"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// The refs ProjectMain reads.
const (
	localRefs  = "refs/heads/"
	originRefs = "refs/remotes/origin/"
	originHead = originRefs + "HEAD"
)

// ProjectMain is a project's main branch as its main checkout's refs name it,
// and the branch checked out there.
type ProjectMain struct {
	Main       string // the main branch; "" when nothing names one
	FromOrigin bool   // origin's default branch named it
	Checked    string // the branch checked out; "" when HEAD is at no branch
}

// ReadProjectMain reads which branch of the main checkout at root is the
// project's main branch: the first that exists of the local branch origin's
// default names, the local branch main, the local branch master, and the
// branch checked out. MainBranch, in contrast, answers the branch checked out
// whatever it is.
func ReadProjectMain(r execx.Runner, root string) (ProjectMain, error) {
	// one command that answers nothing for a ref that is missing, so that a
	// failure is always git's own and never "no such branch"
	out, err := r.Run(root, "git", "for-each-ref", "--format=%(refname) %(HEAD)%(symref)", strings.TrimSuffix(localRefs, "/"), originHead)
	if err != nil {
		return ProjectMain{}, fmt.Errorf("read the branches of the main checkout %s to tell which is main: %w: %s", root, err, strings.TrimSpace(out))
	}
	var p ProjectMain
	local := map[string]bool{}
	origin := ""
	for _, line := range strings.Split(out, "\n") {
		ref, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		if ref == originHead {
			origin = strings.TrimPrefix(strings.TrimSpace(rest), originRefs)
			continue
		}
		name, ok := strings.CutPrefix(ref, localRefs)
		if !ok {
			continue
		}
		local[name] = true
		if strings.HasPrefix(rest, "*") {
			p.Checked = name
		}
	}
	switch {
	case origin != "" && local[origin]:
		p.Main, p.FromOrigin = origin, true
	case local["main"]:
		p.Main = "main"
	case local["master"]:
		p.Main = "master"
	default:
		p.Main = p.Checked
	}
	return p, nil
}

// OffMainError refuses a main checkout that is not on the project's main
// branch, naming both and what to do.
type OffMainError struct {
	Root string // the main checkout
	ProjectMain
}

// Error says which branch is checked out, which is main, and how to put the
// main checkout back on it.
func (e *OffMainError) Error() string {
	at := "on the branch " + e.Checked
	if e.Checked == "" {
		at = "on no branch, with a detached HEAD or no commit yet"
	}
	if e.Main == "" {
		return fmt.Sprintf("the main checkout %s is %s, and no branch main or master is there to go back to; check out the project's main branch there with git switch <branch>", e.Root, at)
	}
	msg := fmt.Sprintf("the main checkout %s is %s, not on the project's main branch %s; commit or carry over its uncommitted files, then run git switch %s there", e.Root, at, e.Main, e.Main)
	if e.FromOrigin {
		msg += fmt.Sprintf(" (origin's default branch names %s as main; git remote set-head origin <branch> corrects a wrong default)", e.Main)
	}
	return msg
}

// RequireOnMain answers the project's main branch when the main checkout at
// root is on it, and an *OffMainError when it is on another branch or none.
func RequireOnMain(r execx.Runner, root string) (string, error) {
	p, err := ReadProjectMain(r, root)
	if err != nil {
		return "", err
	}
	if p.Checked == "" || p.Checked != p.Main {
		return "", &OffMainError{Root: root, ProjectMain: p}
	}
	return p.Main, nil
}
